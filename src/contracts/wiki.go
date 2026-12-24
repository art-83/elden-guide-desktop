package contracts

import (
	"context"

	"github.com/art-83/elden-guide-desktop/src/models"
)

type WikiSearch interface {
	Search(context.Context, models.WikiQuery) (models.WikiResults, error)
}
type WikiReader interface {
	Read(context.Context, models.WikiSection) (models.WikiArticle, error)
}
type VectorSearch interface {
	Nearest(context.Context, models.WikiQuery, string) ([]models.VectorHit, error)
}
type WikiResponder interface {
	Answer(context.Context, string, string, []string) ([]models.WikiClaim, error)
}

type WikiBrowser interface {
	Catalog(context.Context, string) (models.WikiCatalog, error)
}

type WikiDocumentReader interface {
	Document(context.Context, models.WikiSection) (models.WikiArticle, error)
}

type MapReader interface {
	Map(context.Context, string) (models.WikiMap, error)
}

type MapPointReader interface {
	MapPoint(context.Context, string) (models.MapPointState, error)
}

type NearbyReader interface {
	MapFrame(context.Context, string) (*models.MapFrame, error)
	NearbyPoints(context.Context, models.WikiQuery, string, models.MapPosition) ([]models.NearbyPoint, error)
}

type WorldReader interface {
	MapFrame(context.Context, string) (*models.MapFrame, error)
	WorldPoints(context.Context, string, string, models.MapPosition) ([]models.WorldPoint, error)
}

// WikiLibrary manages the wikis on this computer. Choose asks for a file or folder and
// installs it. An empty build means the user cancelled.
type WikiLibrary interface {
	Editions(context.Context) ([]models.WikiEdition, error)
	Activate(ctx context.Context, id string) error
	Remove(ctx context.Context, id string) error
	Choose(ctx context.Context, folder bool) (models.WikiPackage, error)
	Progress() models.WikiProgress
}

// TitleTranslator maps English page titles to Portuguese. Titles without a match are left out.
type TitleTranslator interface {
	Translations(ctx context.Context, titles []string) (map[string]string, error)
}

type BossReader interface {
	Bosses(context.Context) ([]models.Boss, error)
}

// GraceReader returns a shared list that callers must not modify.
type GraceReader interface {
	Graces(context.Context) ([]models.Grace, error)
}
