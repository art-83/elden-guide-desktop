package wiki

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// Bosses returns one entry per encounter. Wiki markers repeat encounters and
// may lack flags, so they only contribute translated titles.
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
	return bosses, rows.Err()
}
