package models

type WikiQuery struct {
	Slot     *int   `json:"slot,omitempty"`
	Query    string `json:"query"`
	Language string `json:"language"`
	Mode     string `json:"mode"`
	Category string `json:"category"`
	Limit    int    `json:"limit"`
	Expand   bool   `json:"expand"`
	Rerank   bool   `json:"rerank"`
}

type Evidence struct {
	QueryPart string  `json:"-"`
	ID        int     `json:"chunkId"`
	PageID    int     `json:"pageId"`
	Section   string  `json:"section"`
	Revision  int     `json:"revision"`
	Language  string  `json:"language"`
	Position  int     `json:"position"`
	Title     string  `json:"title"`
	Heading   string  `json:"heading"`
	Content   string  `json:"content"`
	Source    string  `json:"source"`
	Path      string  `json:"path"`
	Score     float64 `json:"score"`
	Reason    string  `json:"reason"`
}

type WikiResults struct {
	ResolvedQuery string     `json:"resolvedQuery,omitempty"`
	Ambiguous     bool       `json:"ambiguous,omitempty"`
	Build         string     `json:"build"`
	Mode          string     `json:"mode"`
	Warning       string     `json:"warning,omitempty"`
	Hits          []Evidence `json:"hits"`
}

type WikiSection struct {
	Build    string `json:"build"`
	Language string `json:"language"`
	PageID   int    `json:"pageId"`
	Section  string `json:"section"`
}

type WikiLink struct {
	PageID  int    `json:"pageId"`
	Section string `json:"section"`
	Title   string `json:"title"`
}

type WikiArticle struct {
	MapTargets []string `json:"mapTargets,omitempty"`
	Parts      []string `json:"-"`
	WikiSection
	Title     string     `json:"title"`
	Heading   string     `json:"heading"`
	HTML      string     `json:"html"`
	PlainText string     `json:"-"`
	Revision  int        `json:"revision"`
	Source    string     `json:"source"`
	Links     []WikiLink `json:"links"`
	Sections  []WikiLink `json:"sections"`
}

type VectorHit struct {
	ID    int     `json:"id"`
	Score float64 `json:"score"`
}

type WikiClaim struct {
	Answer string `json:"answer"`
	Source int    `json:"source"`
	Quote  string `json:"quote"`
}

type WikiAnswer struct {
	Nearby     *NearbyResult `json:"nearby,omitempty"`
	Statements []string      `json:"statements"`
	Results    WikiResults   `json:"results"`
	Citations  []Evidence    `json:"citations"`
	Status     string        `json:"status"`
}

type WeaponMapping struct {
	PageID   int
	GameID   uint32
	Revision int
	Minimum  Attributes
}

type RequirementResult struct {
	Slot         int    `json:"slot"`
	Name         string `json:"name"`
	MeetsMinimum *bool  `json:"meetsMinimum"`
}

type WikiCategory struct {
	Path   string `json:"path"`
	Parent string `json:"parent"`
	Title  string `json:"title"`
}

type WikiPage struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Section  string `json:"section"`
}

type WikiCatalog struct {
	Build      string         `json:"build"`
	Categories []WikiCategory `json:"categories"`
	Pages      []WikiPage     `json:"pages"`
}

// WikiPassage is the shareable subset of locally ranked evidence.
type WikiPassage struct {
	Source   string `json:"source,omitempty"`
	Revision int    `json:"revision,omitempty"`
	Title    string `json:"title"`
	Section  string `json:"section"`
	Heading  string `json:"heading"`
	Text     string `json:"text"`
}
type PassageResult struct {
	Ambiguous bool          `json:"ambiguous"`
	Passages  []WikiPassage `json:"passages"`
}
