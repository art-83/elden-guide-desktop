package wiki

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

// Graces loads the list once because every snapshot read resolves places.
func (s *Store) Graces(ctx context.Context) ([]models.Grace, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	s.graceMu.Lock()
	defer s.graceMu.Unlock()
	if s.graces != nil {
		return s.graces, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.title,p.map_id,p.x,p.y,p.z,
 coalesce((SELECT min(t.title) FROM map_points w JOIN map_pt t ON t.layer=w.layer AND t.marker_id=w.marker_id
 WHERE w.source='wiki' AND w.event_kind='activated' AND w.event_flag=p.event_flag),'')
 FROM map_points p WHERE p.source='grace' AND p.map_id IS NOT NULL AND p.x IS NOT NULL
 ORDER BY p.map_id,p.event_flag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	graces := []models.Grace{}
	for rows.Next() {
		var g models.Grace
		if err := rows.Scan(&g.Title, &g.MapID, &g.X, &g.Y, &g.Z, &g.Translation); err != nil {
			return nil, err
		}
		graces = append(graces, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.graces = graces
	return graces, nil
}
