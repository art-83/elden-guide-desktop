package desktop

import "context"

func ForwardSaveUpdates(ctx context.Context, updates <-chan struct{}, emit func()) {
	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-updates:
			if !ok || ctx.Err() != nil {
				return
			}
			emit()
		}
	}
}
