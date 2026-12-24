package wiki

import (
	"context"
	"errors"

	"github.com/art-83/elden-guide-desktop/src/models"
)

func (s *Store) Map(ctx context.Context, layer string) (models.WikiMap, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m := models.WikiMap{Layer: layer}
	if err := s.ready(); err != nil {
		return m, err
	}
	s.atlasMu.Lock()
	defer s.atlasMu.Unlock()
	if err := ctx.Err(); err != nil {
		return m, err
	}
	if cached, ok := s.layers[layer]; ok {
		return cached, nil
	}
	if err := s.db.QueryRowContext(ctx, "SELECT image FROM map_layers WHERE layer=?", layer).Scan(&m.Image); err != nil {
		return m, errors.New("map unavailable: run make wiki-maps and restart")
	}
	if levels, err := s.db.QueryContext(ctx, "SELECT size,image FROM map_levels WHERE layer=? ORDER BY size", layer); err == nil {
		for levels.Next() {
			var l models.MapLevel
			if err := levels.Scan(&l.Size, &l.Image); err != nil {
				levels.Close()
				return m, err
			}
			m.Levels = append(m.Levels, l)
		}
		levels.Close()
		if err := levels.Err(); err != nil {
			return m, err
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT marker_id,category,title,description,x,y,icon,coalesce(photo,''),coalesce(page_id,0) FROM map_markers WHERE layer=? ORDER BY title,marker_id`, layer)
	if err != nil {
		return m, err
	}
	defer rows.Close()
	for rows.Next() {
		var p models.MapMarker
		if err := rows.Scan(&p.ID, &p.Category, &p.Title, &p.Description, &p.X, &p.Y, &p.Icon, &p.Photo, &p.PageID); err != nil {
			return m, err
		}
		m.Markers = append(m.Markers, p)
	}
	if err := rows.Err(); err != nil {
		return m, err
	}
	if len(m.Markers) == 0 {
		return m, errors.New("no map markers available")
	}
	byID := make(map[string]*models.MapMarker, len(m.Markers))
	for i := range m.Markers {
		byID[m.Markers[i].ID] = &m.Markers[i]
	}
	var available, localized bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE name='map_points'),
 EXISTS(SELECT 1 FROM sqlite_master WHERE name='map_pt')`).Scan(&available, &localized); err != nil {
		return m, err
	}
	if localized {
		translations, err := s.db.QueryContext(ctx, "SELECT marker_id,title,description FROM map_pt WHERE layer=?", layer)
		if err != nil {
			return m, err
		}
		defer translations.Close()
		for translations.Next() {
			var id, title, description string
			if err := translations.Scan(&id, &title, &description); err != nil {
				return m, err
			}
			if marker := byID[id]; marker != nil {
				marker.TitlePT, marker.DescriptionPT = title, description
			}
		}
		if err := translations.Err(); err != nil {
			return m, err
		}
	}
	if available {
		events, err := s.db.QueryContext(ctx, `SELECT marker_id,coalesce(event_kind,'region'),coalesce(event_flag,0),coalesce(region_id,0) FROM map_points WHERE layer=? AND marker_id IS NOT NULL AND (event_kind IS NOT NULL OR region_id IS NOT NULL)`, layer)
		if err != nil {
			return m, err
		}
		defer events.Close()
		for events.Next() {
			var id, kind string
			var flag, region uint32
			if err := events.Scan(&id, &kind, &flag, &region); err != nil {
				return m, err
			}
			if marker := byID[id]; marker != nil {
				marker.RegionID = region
				marker.EventKind = kind
				marker.EventFlag = flag
			}
		}
		if err := events.Err(); err != nil {
			return m, err
		}
		m.Frame, err = s.frame(ctx, layer)
		if err != nil {
			return m, err
		}
	}
	s.layers[layer] = m
	return m, nil
}

// OverlandLocation returns a marker only when exactly one landmark matches.
func (s *Store) OverlandLocation(ctx context.Context, name string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return "", err
	}
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT min(m.marker_id) FROM map_markers m
 LEFT JOIN map_pt t ON t.layer=m.layer AND t.marker_id=m.marker_id
 WHERE m.layer='overland' AND m.category='Locations'
 AND (m.title=?1 COLLATE NOCASE OR t.title=?1 COLLATE NOCASE)
 HAVING count(*)=1`, name).Scan(&id)
	return id, err
}

func (s *Store) MapPoint(ctx context.Context, id string) (models.MapPointState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var p models.MapPointState
	if err := s.ready(); err != nil {
		return p, err
	}
	err := s.db.QueryRowContext(ctx, `SELECT p.point_id,p.title,p.map_id,p.x,p.y,p.z,p.precision,CASE WHEN p.region_id IS NOT NULL THEN 'region' ELSE p.event_kind END,p.event_flag,p.region_id,p.layer,
 coalesce(p.map_x,m.display_x)*l.width, coalesce(p.map_y,m.display_y)*l.height
 FROM map_points p LEFT JOIN map_pixels m ON m.point_id=p.point_id LEFT JOIN map_layers l ON l.layer=p.layer WHERE p.point_id=?`, id).Scan(&p.ID, &p.Title, &p.MapID, &p.X, &p.Y, &p.Z, &p.Precision, &p.EventKind, &p.Flag, &p.RegionID, &p.Layer, &p.PixelX, &p.PixelY)
	return p, err
}

func (s *Store) frame(ctx context.Context, layer string) (*models.MapFrame, error) {
	if cached := s.frames[layer]; cached != nil {
		return cached, nil
	}
	f := &models.MapFrame{Transforms: make(map[models.MapTile][]models.MapTransform)}
	err := s.db.QueryRowContext(ctx, `SELECT left_x,span_x,top_z,span_z,width,height FROM map_frames JOIN map_layers USING(layer) WHERE layer=?`, layer).Scan(&f.Left, &f.SpanX, &f.Top, &f.SpanZ, &f.Width, &f.Height)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT area,tx,tz,sx,sz,target,dx,dz,px,pz FROM map_transforms ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tile models.MapTile
		var r models.MapTransform
		if err := rows.Scan(&tile[0], &tile[1], &tile[2], &r.SourceX, &r.SourceZ, &r.Target[0], &r.Target[1], &r.Target[2], &r.TargetX, &r.TargetZ); err != nil {
			return nil, err
		}
		f.Transforms[tile] = append(f.Transforms[tile], r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.frames[layer] = f
	return f, nil
}
