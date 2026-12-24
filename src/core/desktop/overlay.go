//go:build desktop || bindings || dev

package desktop

type overlayLayout struct {
	x, y, width, height int32
	pinned              bool
}

var updateOverlay func(overlayLayout)

var dragTrace DragTrace

func (m *Melina) TraceDrag(samples []DragSample) error {
	return dragTrace.Save(samples)
}
