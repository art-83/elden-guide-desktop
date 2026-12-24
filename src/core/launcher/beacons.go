package launcher

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/art-83/elden-guide-desktop/src/models"
)

const (
	magic       = 0x31424745
	slots       = 10
	replyWindow = 6 * time.Second
	// A started request can no longer be withdrawn.
	finishWindow = 6 * time.Second
)

const (
	operationList uint32 = iota + 1
	operationAdd
	operationRemove
	operationStop
)

var (
	errNoCharacter = errors.New("no character is active; load one first")
	ErrGameClosed  = errors.New("the game is not open through the launcher")
	errUncertain   = errors.New("the game received the request but did not confirm it; list the beacons before trying again")
)

// Little-endian file formats shared with src/native/beacon_mod/dll.c.
type request struct {
	Magic, Token        uint32
	Deadline            uint64
	Operation, Argument uint32
	X, Y                float32
}

type record struct {
	ID          int32
	X, Y        float32
	Layer, Icon uint8
	Flags       uint16
}

type response struct {
	Magic, Token    uint32
	Result          int32
	ID, Used, Limit uint32
	Records         [slots]record
	Order           [slots]int32
}

// Beacons talks to the library loaded in the running game through its session directory.
type Beacons struct {
	cache string
	game  Game
}

func NewBeacons(cache string, game Game) Beacons { return Beacons{cache: cache, game: game} }

func (b Beacons) List(ctx context.Context) (models.GameBeacons, error) {
	reply, err := b.send(ctx, request{Operation: operationList})
	return reply.beacons(), err
}

func (b Beacons) Add(ctx context.Context, layer uint32, point models.MapPoint) (uint32, models.GameBeacons, error) {
	reply, err := b.send(ctx, request{Operation: operationAdd, Argument: layer, X: float32(point.X), Y: float32(point.Y)})
	return reply.ID, reply.beacons(), err
}

func (b Beacons) Remove(ctx context.Context, id uint32) (models.GameBeacons, error) {
	reply, err := b.send(ctx, request{Operation: operationRemove, Argument: id})
	return reply.beacons(), err
}

func activeSession(cache string, game Game) string {
	if game == nil || cache == "" {
		return ""
	}
	sessions, _ := filepath.Glob(filepath.Join(cache, "session-*"))
	for _, session := range sessions {
		if game.Loaded(filepath.Join(session, library)) {
			return session
		}
	}
	return ""
}

func (b Beacons) send(ctx context.Context, r request) (response, error) {
	return sendSession(ctx, activeSession(b.cache, b.game), r)
}

func sendSession(ctx context.Context, session string, r request) (response, error) {
	var none response
	if err := ctx.Err(); err != nil {
		return none, err
	}
	if session == "" {
		return none, ErrGameClosed
	}
	r.Magic, r.Token = magic, rand.Uint32()
	r.Deadline = uint64(time.Now().Add(replyWindow).Unix())
	var data bytes.Buffer
	if err := binary.Write(&data, binary.LittleEndian, r); err != nil {
		return none, err
	}
	path := filepath.Join(session, "request")
	draft := filepath.Join(session, fmt.Sprintf("draft-%08x", r.Token))
	if err := os.WriteFile(draft, data.Bytes(), 0o600); err != nil {
		return none, errors.New("cannot reach the game session")
	}
	// Linking fails when another request is waiting, so none is overwritten.
	err := os.Link(draft, path)
	_ = os.Remove(draft)
	if err != nil {
		return none, errors.New("the game is busy with another beacon request")
	}
	answer := filepath.Join(session, fmt.Sprintf("response-%08x", r.Token))
	withdraw := time.After(replyWindow)
	cancelled := ctx.Done()
	var expired <-chan time.Time
	for {
		if r.Operation == operationStop {
			if _, err := os.Stat(session); os.IsNotExist(err) {
				return none, nil
			}
		}
		if data, err := os.ReadFile(answer); err == nil {
			_ = os.Remove(answer)
			return parse(data, r.Token)
		}
		select {
		case <-time.After(20 * time.Millisecond):
			continue
		case <-expired:
			return none, errUncertain
		case <-withdraw:
		case <-cancelled:
		}
		withdraw, cancelled = nil, nil
		if os.Remove(path) == nil {
			if ctx.Err() != nil {
				return none, ctx.Err()
			}
			return none, errors.New("the game did not respond and nothing was changed")
		}
		if expired == nil {
			expired = time.After(finishWindow)
		}
	}
}

func parse(data []byte, token uint32) (response, error) {
	var r response
	if len(data) != binary.Size(r) || binary.Read(bytes.NewReader(data), binary.LittleEndian, &r) != nil ||
		r.Magic != magic || r.Token != token {
		return response{}, errUncertain
	}
	switch r.Result {
	case 0:
		return r, nil
	case -1:
		return r, errors.New("the game did not accept the request and nothing was changed")
	case 1:
		return r, errors.New("this game version is not supported")
	case 2:
		return r, errNoCharacter
	case 4:
		return r, fmt.Errorf("all %d beacons are in use; remove one first", r.Limit)
	case 5:
		return r, errors.New("a beacon already exists at this position")
	case 6:
		return r, errors.New("the position is outside the map")
	case 7:
		return r, errUncertain
	case 8:
		return r, errors.New("no active beacon has this ID")
	}
	return r, errors.New("the game returned unexpected beacon data and nothing was changed")
}

func (r response) beacons() models.GameBeacons {
	list := models.GameBeacons{Used: int(r.Used), Limit: int(r.Limit), Items: []models.GameBeacon{}}
	for i, slot := range r.Order {
		if i >= list.Used || slot < 0 || slot >= slots {
			break
		}
		item := r.Records[slot]
		list.Items = append(list.Items, models.GameBeacon{ID: uint32(item.ID), Slot: int(slot) + 1, Order: i + 1,
			Layer: item.Layer, X: float64(item.X), Y: float64(item.Y)})
	}
	return list
}
