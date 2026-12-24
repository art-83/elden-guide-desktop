package models

// WikiPackage describes a wiki edition that can be moved between installations.
type WikiPackage struct {
	Format  int    `json:"format"`
	Build   string `json:"build"`
	Pages   int    `json:"pages"`
	Vectors bool   `json:"vectors"`
	SHA256  string `json:"sha256"`
}

// WikiEdition is a wiki kept on this computer.
type WikiEdition struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Pages   int    `json:"pages"`
	Vectors bool   `json:"vectors"`
	Size    int64  `json:"size"`
	Current bool   `json:"current"`
}

// WikiProgress is how far an installation is. A zero total means the length is unknown.
type WikiProgress struct {
	Stage string `json:"stage"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
}
