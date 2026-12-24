package backend_test

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/art-83/elden-guide-desktop/src/core/launcher"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func beaconSession(t *testing.T) (launcher.Beacons, string) {
	t.Helper()
	cache := t.TempDir()
	session := filepath.Join(cache, "session-1")
	if err := os.Mkdir(session, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(session, "elden_guide_beacon.dll"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	game := newFakeGame(t)
	game.set(t, "loaded", true)
	return launcher.NewBeacons(cache, game), session
}

// answer plays the library: it claims one request and replies with two beacons.
func answer(t *testing.T, session string, result int32) <-chan []byte {
	received := make(chan []byte, 1)
	go func() {
		defer close(received)
		path, claimed := filepath.Join(session, "request"), filepath.Join(session, "claimed")
		for os.Rename(path, claimed) != nil {
			if t.Context().Err() != nil {
				return
			}
			time.Sleep(time.Millisecond)
		}
		data, _ := os.ReadFile(claimed)
		reply := make([]byte, 224)
		copy(reply, data[:8])
		put := binary.LittleEndian.PutUint32
		put(reply[8:], uint32(result))
		put(reply[12:], 9)
		put(reply[16:], 2)
		put(reply[20:], 5)
		for slot := range 10 {
			put(reply[24+16*slot:], ^uint32(0))
			put(reply[184+4*slot:], ^uint32(0))
		}
		put(reply[24:], 9)
		put(reply[24+32:], 6)
		_, _ = binary.Encode(reply[28+32:], binary.LittleEndian, float32(3616.5))
		put(reply[184:], 2)
		put(reply[188:], 0)
		draft := filepath.Join(session, "response.tmp")
		_ = os.WriteFile(draft, reply, 0o600)
		_ = os.Rename(draft, filepath.Join(session, "response-"+hexToken(data[4:8])))
		_ = os.Remove(claimed)
		received <- data
	}()
	return received
}

func hexToken(data []byte) string {
	const digits = "0123456789abcdef"
	token := binary.LittleEndian.Uint32(data)
	out := make([]byte, 8)
	for i := range out {
		out[i] = digits[token>>(28-4*i)&15]
	}
	return string(out)
}

func TestBeaconsKeepCreationOrder(t *testing.T) {
	beacons, session := beaconSession(t)
	received := answer(t, session, 0)
	list, err := beacons.List(t.Context())
	<-received
	if err != nil || list.Used != 2 || list.Limit != 5 || len(list.Items) != 2 {
		t.Fatal(list, err)
	}
	if first := list.Items[0]; first.ID != 6 || first.Slot != 3 || first.Order != 1 || first.X != 3616.5 {
		t.Fatal(first)
	}
	if second := list.Items[1]; second.ID != 9 || second.Slot != 1 || second.Order != 2 {
		t.Fatal(second)
	}
}

func TestBeaconRequests(t *testing.T) {
	beacons, session := beaconSession(t)
	received := answer(t, session, 0)
	id, _, err := beacons.Add(t.Context(), 0, models.MapPoint{X: 10, Y: 20})
	data := <-received
	if err != nil || id != 9 || len(data) != 32 || binary.LittleEndian.Uint32(data[16:]) != 2 {
		t.Fatal(id, data, err)
	}
	var xy [2]float32
	if _, err := binary.Decode(data[24:], binary.LittleEndian, &xy); err != nil || xy != [2]float32{10, 20} {
		t.Fatal(xy, err)
	}
	received = answer(t, session, 0)
	if _, err := beacons.Remove(t.Context(), 6); err != nil {
		t.Fatal(err)
	}
	if data := <-received; binary.LittleEndian.Uint32(data[16:]) != 3 || binary.LittleEndian.Uint32(data[20:]) != 6 {
		t.Fatal(data)
	}
	for result, text := range map[int32]string{-1: "nothing was changed", 2: "no character", 4: "all 5 beacons", 7: "did not confirm", 8: "this ID", 99: "unexpected"} {
		received = answer(t, session, result)
		_, _, err := beacons.Add(t.Context(), 0, models.MapPoint{})
		<-received
		if err == nil || !strings.Contains(err.Error(), text) {
			t.Fatal(result, err)
		}
	}
	if left, _ := os.ReadDir(session); len(left) != 1 {
		t.Fatal("exchange files kept", left)
	}
}

func TestBeaconRequestsAreNeverQueued(t *testing.T) {
	if _, err := launcher.NewBeacons(t.TempDir(), newFakeGame(t)).List(t.Context()); err != launcher.ErrGameClosed {
		t.Fatal(err)
	}
	beacons, session := beaconSession(t)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, _, err := beacons.Add(ctx, 0, models.MapPoint{X: 1, Y: 1}); err == nil {
		t.Fatal("unanswered request accepted")
	}
	if _, err := os.Stat(filepath.Join(session, "request")); !os.IsNotExist(err) {
		t.Fatal("abandoned request can still run", err)
	}
	if err := os.WriteFile(filepath.Join(session, "request"), []byte("other"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := beacons.List(t.Context()); err == nil || !strings.Contains(err.Error(), "busy") {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(session, "request")); string(data) != "other" {
		t.Fatal("waiting request replaced")
	}
}

func TestGameActivityDistinguishesLiveState(t *testing.T) {
	_, session := beaconSession(t)
	process := newFakeGame(t)
	b := launcher.NewBeacons(filepath.Dir(session), process)
	if s := b.Activity(t.Context()); s.Running || s.WorldStatus != "inactive" {
		t.Fatal(s)
	}
	process.set(t, "running", true)
	if s := b.Activity(t.Context()); !s.Running || s.ModLoaded || s.WorldStatus != "unknown" {
		t.Fatal(s)
	}
	process.set(t, "loaded", true)
	for _, tc := range []struct {
		result int32
		want   string
	}{{2, "inactive"}, {0, "active"}, {1, "unknown"}} {
		received := answer(t, session, tc.result)
		state := b.Activity(t.Context())
		if !state.Running || !state.ModLoaded || state.WorldStatus != tc.want || binary.LittleEndian.Uint32((<-received)[16:]) != 1 {
			t.Fatal(state)
		}
	}
}

func TestScreenshotRequiresActiveCharacter(t *testing.T) {
	if _, err := launcher.NewBeacons(t.TempDir(), newFakeGame(t)).CaptureGame(t.Context()); err == nil {
		t.Fatal("capture with no game")
	}
	_, session := beaconSession(t)
	g := newFakeGame(t)
	g.set(t, "running", true)
	g.set(t, "loaded", true)
	b := launcher.NewBeacons(filepath.Dir(session), g)
	received := answer(t, session, 2)
	if _, err := b.CaptureGame(t.Context()); err == nil || !strings.Contains(err.Error(), "active character") {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32((<-received)[16:]) != 1 {
		t.Fatal("capture attempted a write")
	}
}
