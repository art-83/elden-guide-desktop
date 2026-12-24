package launcher

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/art-83/elden-guide-desktop/src/models"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/composite"
	"github.com/jezek/xgb/xproto"
)

func captureWindow(library string) (models.GameFrame, error) {
	for _, path := range processes() {
		maps, err := os.ReadFile(filepath.Join(path, "maps"))
		if err != nil || !strings.Contains(string(maps), library) {
			continue
		}
		pid, err := strconv.ParseUint(filepath.Base(path), 10, 32)
		if err == nil {
			return captureXWindow(uint32(pid))
		}
	}
	return models.GameFrame{}, errCapture
}

func captureXWindow(pid uint32) (models.GameFrame, error) {
	var empty models.GameFrame
	c, err := xgb.NewConn()
	if err != nil {
		return empty, errCapture
	}
	defer c.Close()
	setup := xproto.Setup(c)
	if setup.ImageByteOrder != xproto.ImageOrderLSBFirst || composite.Init(c) != nil {
		return empty, errCapture
	}
	if _, err := composite.QueryVersion(c, 0, 4).Reply(); err != nil {
		return empty, errCapture
	}
	property := func(w xproto.Window, name string, kind xproto.Atom, length uint32) []byte {
		atom, err := xproto.InternAtom(c, true, uint16(len(name)), name).Reply()
		if err != nil || atom.Atom == 0 {
			return nil
		}
		r, err := xproto.GetProperty(c, false, w, atom.Atom, kind, 0, length).Reply()
		if err != nil || r.Type == 0 {
			return nil
		}
		return r.Value
	}
	owner := func(w xproto.Window) bool {
		data := property(w, "_NET_WM_PID", xproto.AtomCardinal, 1)
		if len(data) != 4 || xgb.Get32(data) != pid {
			return false
		}
		title := property(w, "_NET_WM_NAME", xproto.AtomAny, 128)
		if len(title) == 0 {
			title = property(w, "WM_NAME", xproto.AtomAny, 128)
		}
		return gameTitle(string(title))
	}
	root := setup.DefaultScreen(c).Root
	ids := property(root, "_NET_CLIENT_LIST", xproto.AtomWindow, 4096)
	for len(ids) >= 4 {
		w := xproto.Window(xgb.Get32(ids))
		ids = ids[4:]
		if w == root || !owner(w) {
			continue
		}
		attr, err := xproto.GetWindowAttributes(c, w).Reply()
		if err != nil || attr.MapState != xproto.MapStateViewable {
			continue
		}
		// Read only the compositor's backing pixmap, never the desktop or overlapping windows.
		pix, err := xproto.NewPixmapId(c)
		if err != nil || composite.NameWindowPixmapChecked(c, w, pix).Check() != nil {
			return empty, errCapture
		}
		defer xproto.FreePixmap(c, pix)
		geom, err := xproto.GetGeometry(c, xproto.Drawable(pix)).Reply()
		if err != nil || geom.Depth != 24 && geom.Depth != 32 {
			return empty, errCapture
		}
		frame := models.GameFrame{Width: int(geom.Width), Height: int(geom.Height)}
		if !frame.ValidSize() || !owner(w) {
			return empty, errCapture
		}
		img, err := xproto.GetImage(c, xproto.ImageFormatZPixmap, xproto.Drawable(pix), 0, 0, geom.Width, geom.Height, 0xffffffff).Reply()
		if err != nil || len(img.Data) != frame.Width*frame.Height*4 {
			return empty, errCapture
		}
		frame.Pixels = img.Data
		return frame, nil
	}
	return empty, errCapture
}
