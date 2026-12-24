package wiki

import (
	"context"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// Bosses returns one entry per encounter. Wiki markers repeat encounters and
// may lack flags, so they only contribute translated titles. Page titles fill the rest.
func (s *Store) Bosses(ctx context.Context) ([]models.Boss, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.title,coalesce(p.map_id,''),p.event_flag,
 coalesce((SELECT min(t.title) FROM map_points w JOIN map_pt t ON t.layer=w.layer AND t.marker_id=w.marker_id
 WHERE w.source='wiki' AND w.event_kind='defeated' AND w.event_flag=p.event_flag),'')
 FROM map_points p WHERE p.source='boss' AND p.event_kind='defeated' AND p.event_flag>0
 ORDER BY p.title,p.event_flag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bosses []models.Boss
	for rows.Next() {
		var b models.Boss
		if err := rows.Scan(&b.Title, &b.MapID, &b.Flag, &b.Translation); err != nil {
			return nil, err
		}
		bosses = append(bosses, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return bosses, s.translateBosses(ctx, bosses)
}

func (s *Store) translateBosses(ctx context.Context, bosses []models.Boss) error {
	var titles []string
	for _, b := range bosses {
		name, region := splitRegion(b.Title)
		titles = append(titles, name, region)
	}
	known, err := s.translate(ctx, titles)
	if err != nil {
		return err
	}
	for i := range bosses {
		b := &bosses[i]
		name, region := splitRegion(b.Title)
		if b.Translation == "" {
			b.Translation = known[name]
		}
		// Repeated encounters differ only by the region after the name.
		if region == "" || b.Translation == "" || strings.HasSuffix(b.Translation, ")") {
			continue
		}
		if place := known[region]; place != "" {
			region = place
		}
		b.Translation += " (" + region + ")"
	}
	return nil
}

func splitRegion(title string) (name, region string) {
	name, region, _ = strings.Cut(strings.TrimSuffix(title, ")"), " (")
	return name, region
}
