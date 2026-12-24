package wiki

import "context"

func (s *Store) Translations(ctx context.Context, titles []string) (map[string]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	return s.translate(ctx, titles)
}

func (s *Store) translate(ctx context.Context, titles []string) (map[string]string, error) {
	query, err := s.db.PrepareContext(ctx, `SELECT coalesce(min(t.title),'') FROM page_translations e
 JOIN page_translations t ON t.page_id=e.page_id AND t.language='pt'
 WHERE e.language='en' AND e.title=? COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer query.Close()
	seen, result := map[string]bool{}, map[string]string{}
	for _, title := range titles {
		if title == "" || seen[title] {
			continue
		}
		seen[title] = true
		var name string
		if err := query.QueryRowContext(ctx, title).Scan(&name); err != nil {
			return nil, err
		}
		if name != "" {
			result[title] = name
		}
	}
	return result, nil
}
