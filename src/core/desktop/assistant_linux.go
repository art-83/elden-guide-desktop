//go:build desktop || bindings || dev

package desktop

import (
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"

	"github.com/ebitengine/purego"
)

const (
	edgeLeft     = 0
	edgeTop      = 2
	layerTop     = 2
	layerOverlay = 3
)

// GTK owns the window and executes all layer changes on its main loop.
func prepareOverlay() {
	if os.Getenv("WAYLAND_DISPLAY") == "" || os.Getenv("GDK_BACKEND") == "x11" {
		return
	}
	exe, _ := os.Executable()
	lib, err := purego.Dlopen("libgtk-layer-shell.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil && exe != "" {
		lib, err = purego.Dlopen(filepath.Join(filepath.Dir(exe), "lib", "libgtk-layer-shell.so.0"), purego.RTLD_NOW|purego.RTLD_GLOBAL)
	}
	if err != nil {
		if os.Getenv("DISPLAY") != "" {
			_ = os.Setenv("GDK_BACKEND", "x11")
		}
		return
	}
	runtime.LockOSThread()
	_ = os.Setenv("GDK_BACKEND", "wayland,x11")
	bind := func(name string, f any) { purego.RegisterLibFunc(f, lib, name) }
	var initGTK func(uintptr, uintptr) int32
	var supported func() int32
	bind("gtk_init_check", &initGTK)
	bind("gtk_layer_is_supported", &supported)
	if initGTK(0, 0) == 0 || supported() == 0 {
		if os.Getenv("DISPLAY") != "" && exe != "" {
			_ = os.Setenv("GDK_BACKEND", "x11")
			_ = syscall.Exec(exe, os.Args, os.Environ())
		}
		return
	}
	var containerType, windowType func() uintptr
	var lookup func(string, uintptr) uint32
	var hook func(uint32, uint32, uintptr, uintptr, uintptr) uintptr
	var object func(uintptr) uintptr
	var isType func(uintptr, uintptr) int32
	var initLayer func(uintptr)
	var getWindow func(uintptr) uintptr
	bind("gtk_widget_get_window", &getWindow)
	var namespace func(uintptr, string)
	var layer, zone, keyboard func(uintptr, int32)
	var getMargin func(uintptr, int32) int32
	var anchor, margin, sizeRequest, resize func(uintptr, int32, int32)
	var idle func(uintptr, uintptr) uint32
	bind("gtk_container_get_type", &containerType)
	bind("gtk_window_get_type", &windowType)
	bind("g_signal_lookup", &lookup)
	bind("g_signal_add_emission_hook", &hook)
	bind("g_value_get_object", &object)
	bind("g_type_check_instance_is_a", &isType)
	bind("gtk_layer_init_for_window", &initLayer)
	bind("gtk_layer_set_namespace", &namespace)
	bind("gtk_layer_set_layer", &layer)
	bind("gtk_layer_set_keyboard_mode", &keyboard)
	bind("gtk_layer_set_exclusive_zone", &zone)
	bind("gtk_layer_set_anchor", &anchor)
	bind("gtk_layer_set_margin", &margin)
	bind("gtk_layer_get_margin", &getMargin)
	bind("gtk_widget_set_size_request", &sizeRequest)
	bind("gdk_window_resize", &resize)
	bind("g_idle_add", &idle)
	// Wails adds its content box before realizing the assistant's only GtkWindow.
	hook(lookup("add", containerType()), 0, purego.NewCallback(func(_ uintptr, _ uint32, values, _ uintptr) int32 {
		w := object(values)
		if isType(w, windowType()) == 0 {
			return 1
		}
		initLayer(w)
		namespace(w, "elden-guide-melina")
		layer(w, layerOverlay)
		keyboard(w, 0)
		zone(w, -1)
		anchor(w, edgeLeft, 1)
		anchor(w, edgeTop, 1)
		margin(w, edgeLeft, 32)
		margin(w, edgeTop, 32)
		var pending atomic.Pointer[overlayLayout]
		var width, height int32
		apply := purego.NewCallback(func(_ uintptr) int32 {
			if v := pending.Swap(nil); v != nil {
				level := int32(layerTop)
				if v.pinned {
					level = layerOverlay
				}
				layer(w, level)
				margin(w, edgeLeft, v.x)
				margin(w, edgeTop, v.y)
				dragTrace.Margin(getMargin(w, edgeLeft), getMargin(w, edgeTop))
				if surface := getWindow(w); surface != 0 && (width != v.width || height != v.height) {
					// GTK can freeze the first paint until a real configure event arrives.
					// Coalesce both sizes before painting the requested layout.
					if width == 0 {
						resize(surface, v.width+1, v.height)
					}
					width, height = v.width, v.height
					sizeRequest(w, width, height)
					resize(surface, width, height)
				}
			}
			return 0
		})
		updateOverlay = func(v overlayLayout) {
			if pending.Swap(&v) == nil {
				idle(apply, 0)
			}
		}
		return 0
	}), 0, 0)
}
