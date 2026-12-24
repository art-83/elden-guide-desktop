package world

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/art-83/elden-guide-desktop/src/contracts"
	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/art-83/elden-guide-desktop/src/services/character"
	"github.com/art-83/elden-guide-desktop/src/services/wiki"
)

type Radar struct {
	Snapshots                   contracts.SnapshotProvider
	Game                        contracts.GameActivityReader
	Reader                      contracts.WorldReader
	mu                          sync.Mutex
	mode                        string
	slot                        *int
	generation                  uint64
	checked, delivered, expires time.Time
	pending                     *models.Opportunity
	key                         string
	seen                        map[string]bool
}

func (r *Radar) Silence() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.configure("silent", nil)
}

func (r *Radar) configure(mode string, slot *int) {
	r.generation++
	r.mode = mode
	r.slot = slot
	r.pending = nil
	r.checked = time.Time{}
}

// Execute accepts a mode and optional slot, or a quiet-window signal to
// collect an opportunity. Reading the mode alone never consumes a suggestion.
func (r *Radar) Execute(args ...any) (any, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.mode == "" {
		r.mode = "silent"
	}
	quiet := false
	if len(args) > 0 {
		switch value := args[0].(type) {
		case string:
			if value != "silent" && value != "discreet" && value != "assisted" {
				return nil, errors.New("invalid exploration mode")
			}
			slot, err := character.RequestedSlot(args[1:])
			if err != nil {
				return nil, err
			}
			if value != "silent" {
				c, err := character.SelectSaved(r.Snapshots.Snapshot(), slot)
				if err != nil {
					return nil, err
				}
				selected := c.Slot
				slot = &selected
			}
			r.configure(value, slot)
		case bool:
			if len(args) != 1 {
				return nil, errors.New("invalid exploration poll")
			}
			quiet = value
		default:
			return nil, errors.New("invalid exploration request")
		}
	}
	out := models.Exploration{Mode: r.mode, Slot: r.slot}
	if len(args) == 0 {
		for _, c := range r.Snapshots.Snapshot().Characters {
			out.Characters = append(out.Characters, models.CharacterSummary{Slot: c.Slot, Name: c.Name, Level: c.Level})
		}
	}
	if quiet && r.pending != nil {
		now := time.Now()
		state := r.Snapshots.Snapshot()
		if now.Before(r.expires) && !state.Unavailable && state.UpdatedAt.Equal(r.checked) {
			out.Suggestion = r.pending
			r.delivered = now
			if r.seen == nil {
				r.seen = map[string]bool{}
			}
			r.seen[r.key] = true
		}
		r.pending = nil
	}
	return out, nil
}
func (r *Radar) Run(ctx context.Context, done chan<- struct{}) {
	defer close(done)
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			r.Scan(ctx, now)
		}
	}
}

type frozen struct{ state models.SaveSnapshot }

func (f frozen) Snapshot() models.SaveSnapshot { return f.state }

func (r *Radar) Scan(ctx context.Context, now time.Time) {
	r.mu.Lock()
	slot, generation, checked := r.slot, r.generation, r.checked
	skip := slot == nil || now.Sub(r.delivered) < 10*time.Minute
	r.mu.Unlock()
	if skip {
		return
	}
	state := r.Snapshots.Snapshot()
	if state.Unavailable || state.UpdatedAt.IsZero() || state.UpdatedAt.Equal(checked) || now.Sub(state.UpdatedAt) > 90*time.Second {
		return
	}
	c, err := character.SelectSaved(state, slot)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	active := r.Game.Activity(ctx)
	if !active.Running || !active.ModLoaded || active.WorldStatus != "active" {
		return
	}
	source := frozen{state}
	nearby := wiki.World{Context: ctx, Reader: r.Reader, Snapshot: source}
	raw, err := nearby.Execute(wiki.WorldQuery{Nearby: true, Slot: slot})
	if err != nil || ctx.Err() != nil {
		return
	}
	info, err := (State{Snapshots: source}).Get(slot)
	if err != nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if generation != r.generation || r.checked.Equal(state.UpdatedAt) {
		return
	}
	r.checked = state.UpdatedAt
	r.pending = nil
	best := 1e9
	for _, p := range raw.(models.WorldResult).Points {
		if p.Distance == nil || *p.Distance > 200 || p.Completed != nil && *p.Completed {
			continue
		}
		if p.Category == "Bosses" && *p.Distance < 45 {
			r.pending = nil
			return
		}
		if p.Completed == nil || p.Flag == 0 || p.Title == "" {
			continue
		}
		key := fmt.Sprintf("%d/%s/%d/%d", c.Slot, c.Name, c.NGCycle, p.Flag)
		if r.seen[key] {
			continue
		}
		score := *p.Distance
		switch p.Category {
		case "Bosses":
			name := strings.ToLower(p.Title)
			nocturnal := strings.Contains(name, "deathbird") || strings.Contains(name, "night's cavalry") || strings.Contains(name, "bell bearing hunter")
			if nocturnal && info.EstimatedPeriod != "night" {
				continue
			}
			if nocturnal {
				score -= 45
			}
		case "Weapons", "Talismans":
			if equipped(c.Equipment, p.Title) {
				continue
			}
		case "Flask Upgrades", "Sites of Grace", "Maps":
			score -= 30
		case "Upgrade Materials", "Key Items":
		default:
			continue
		}
		if score < best {
			best = score
			r.pending = &models.Opportunity{Title: p.Title, Translation: p.Translation, Category: p.Category, Direction: p.Direction}
			r.key = key
			r.expires = now.Add(30 * time.Second)
		}
	}
}
func equipped(e models.Equipment, title string) bool {
	for _, hand := range [][3]models.EquippedItem{e.LeftHand, e.RightHand} {
		for _, item := range hand {
			if strings.EqualFold(item.Name, title) {
				return true
			}
		}
	}
	for _, item := range e.Talismans {
		if strings.EqualFold(item.Name, title) {
			return true
		}
	}
	return false
}
