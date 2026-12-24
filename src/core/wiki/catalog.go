package wiki

import (
	"context"
	"errors"
	"github.com/art-83/elden-guide-desktop/src/models"
)

func (s *Store) Catalog(ctx context.Context, lang string) (models.WikiCatalog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	catalog := models.WikiCatalog{Categories: []models.WikiCategory{}, Pages: []models.WikiPage{}}
	if !validLang(lang) {
		return catalog, errors.New("unsupported wiki language")
	}
	if err := s.ready(); err != nil {
		return catalog, err
	}
	catalog.Build = s.build
	rows, err := s.db.QueryContext(ctx, `SELECT path,parent_path,CASE WHEN ?='pt' THEN title_pt ELSE title_en END
 FROM categories WHERE parent_path IS NOT NULL ORDER BY path`, lang)
	if err != nil {
		return catalog, err
	}
	defer rows.Close()
	for rows.Next() {
		var item models.WikiCategory
		if err := rows.Scan(&item.Path, &item.Parent, &item.Title); err != nil {
			return catalog, err
		}
		catalog.Categories = append(catalog.Categories, item)
	}
	if err := rows.Err(); err != nil {
		return catalog, err
	}
	pages, err := s.db.QueryContext(ctx, `SELECT t.page_id,t.title,c.category_path,
 (SELECT section_id FROM sections s WHERE s.page_id=t.page_id AND s.language=t.language ORDER BY position LIMIT 1)
 FROM page_translations t JOIN page_categories c USING(page_id)
 WHERE t.language=? AND t.path NOT LIKE '%wiki-drafts/%' ORDER BY t.title`, lang)
	if err != nil {
		return catalog, err
	}
	defer pages.Close()
	for pages.Next() {
		var page models.WikiPage
		if err := pages.Scan(&page.ID, &page.Title, &page.Category, &page.Section); err != nil {
			return catalog, err
		}
		catalog.Pages = append(catalog.Pages, page)
	}
	return catalog, pages.Err()
}
