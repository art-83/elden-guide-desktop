package wiki

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/models"
)

func (s *Store) WorldPoints(ctx context.Context, name, layer string, origin models.MapPosition) ([]models.WorldPoint, error) {
	return s.worldPoints(ctx, name, layer, origin, false)
}

// ExplorationMap excludes unrelated markers before limiting nearby candidates.
type ExplorationMap struct{ *Store }

func (m ExplorationMap) WorldPoints(ctx context.Context, name, layer string, origin models.MapPosition) ([]models.WorldPoint, error) {
	return m.worldPoints(ctx, name, layer, origin, true)
}

func (s *Store) worldPoints(ctx context.Context, name, layer string, origin models.MapPosition, exploring bool) ([]models.WorldPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT p.point_id,coalesce(p.wiki_marker_id,''),p.title,coalesce(t.title,''),p.layer,p.pixel_x,p.pixel_y,coalesce(p.event_kind,''),coalesce(p.event_flag,0),coalesce(p.region_id,0),coalesce(m.category,'')
 FROM map_pixels p LEFT JOIN map_pt t ON t.layer=p.layer AND t.marker_id=p.wiki_marker_id
 LEFT JOIN map_markers m ON m.layer=p.layer AND m.marker_id=p.wiki_marker_id
 WHERE (?1='' OR p.layer=?1) AND (?2='' OR instr(lower(p.title),lower(?2))>0 OR instr(lower(t.title),lower(?2))>0)
 AND (NOT ?5 OR m.category='Bosses' OR (p.event_flag>0 AND m.category IN
 ('Weapons','Talismans','Flask Upgrades','Sites of Grace','Maps','Upgrade Materials','Key Items')))
 ORDER BY CASE WHEN ?1='' THEN 0 ELSE (p.pixel_x-?3)*(p.pixel_x-?3)+(p.pixel_y-?4)*(p.pixel_y-?4) END,p.point_id LIMIT 10`, layer, name, origin.PixelX, origin.PixelY, exploring)
	if err != nil {
		return nil, errors.New("map lookup unavailable")
	}
	defer rows.Close()
	points := []models.WorldPoint{}
	for rows.Next() {
		var p models.WorldPoint
		if err = rows.Scan(&p.ID, &p.Marker, &p.Title, &p.Translation, &p.Layer, &p.PixelX, &p.PixelY, &p.Event, &p.Flag, &p.Region, &p.Category); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, rows.Err()
}
