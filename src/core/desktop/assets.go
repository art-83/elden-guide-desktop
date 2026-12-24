package desktop

import "io/fs"

func FrontendAssets(files fs.FS) (fs.FS, error) {
	return fs.Sub(files, "views/dist")
}
