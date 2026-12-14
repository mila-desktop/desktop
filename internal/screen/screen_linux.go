//go:build linux && cgo

package screen

/*
#cgo pkg-config: gtk+-3.0

#include <gtk/gtk.h>
#include <gdk/gdk.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
	int x;
	int y;
	int width;
	int height;
	int primary;
} MilaMonitorInfo;

typedef struct {
	int x;
	int y;
	int width;
	int height;
	int maximized;
	int valid;
} MilaWinGeom;

static void milaApplyFontSettings(void) {
	static int applied = 0;
	if (applied) {
		return;
	}
	GtkSettings *settings = gtk_settings_get_default();
	if (settings == NULL) {
		return;
	}
	applied = 1;
	g_object_set(
		settings,
		"gtk-xft-antialias", 1,
		"gtk-xft-hinting", 1,
		"gtk-xft-hintstyle", "hintslight",
		"gtk-xft-rgba", "rgb",
		NULL
	);
}

static int milaEnsureDisplay(void) {
	if (gdk_display_get_default() != NULL) {
		milaApplyFontSettings();
		return 1;
	}
	const char *disp = g_getenv("DISPLAY");
	const char *way = g_getenv("WAYLAND_DISPLAY");
	if ((disp == NULL || disp[0] == '\0') && (way == NULL || way[0] == '\0')) {
		return 0;
	}
	if (gtk_init_check(0, NULL)) {
		milaApplyFontSettings();
		return 1;
	}
	return 0;
}

typedef void (*MilaTaskFn)(void *arg);

typedef struct {
	MilaTaskFn fn;
	void *arg;
	GMutex mu;
	GCond cond;
	int done;
} MilaDispatch;

static gboolean milaRunDispatched(gpointer data) {
	MilaDispatch *d = (MilaDispatch *)data;
	d->fn(d->arg);
	g_mutex_lock(&d->mu);
	d->done = 1;
	g_cond_signal(&d->cond);
	g_mutex_unlock(&d->mu);
	return G_SOURCE_REMOVE;
}

static void milaOnMainThread(MilaTaskFn fn, void *arg) {
	GMainContext *ctx = g_main_context_default();
	if (gtk_main_level() == 0 || (ctx != NULL && g_main_context_is_owner(ctx))) {
		fn(arg);
		return;
	}
	MilaDispatch d;
	d.fn = fn;
	d.arg = arg;
	d.done = 0;
	g_mutex_init(&d.mu);
	g_cond_init(&d.cond);
	g_idle_add_full(G_PRIORITY_HIGH_IDLE, milaRunDispatched, &d, NULL);
	g_mutex_lock(&d.mu);
	while (!d.done) {
		g_cond_wait(&d.cond, &d.mu);
	}
	g_mutex_unlock(&d.mu);
	g_cond_clear(&d.cond);
	g_mutex_clear(&d.mu);
}

static GtkWindow *milaFindWindow(const char *title) {
	GList *list = gtk_window_list_toplevels();
	GtkWindow *fallback = NULL;
	for (GList *l = list; l != NULL; l = l->next) {
		GtkWindow *w = GTK_WINDOW(l->data);
		if (!GTK_IS_WINDOW(w)) {
			continue;
		}
		if (gtk_window_get_window_type(w) != GTK_WINDOW_TOPLEVEL) {
			continue;
		}
		if (fallback == NULL) {
			fallback = w;
		}
		if (title != NULL && title[0] != '\0') {
			const char *wt = gtk_window_get_title(w);
			if (wt != NULL && g_ascii_strcasecmp(wt, title) == 0) {
				g_list_free(list);
				return w;
			}
		}
	}
	g_list_free(list);
	return fallback;
}

typedef struct {
	int count;
	MilaMonitorInfo *items;
} MilaEnumMonitorsArg;

static void milaEnumMonitorsTask(void *raw) {
	MilaEnumMonitorsArg *arg = (MilaEnumMonitorsArg *)raw;
	if (!milaEnsureDisplay()) {
		return;
	}
	GdkDisplay *display = gdk_display_get_default();
	if (display == NULL) {
		return;
	}
	int n = gdk_display_get_n_monitors(display);
	if (n <= 0) {
		return;
	}
	GdkMonitor *prim = gdk_display_get_primary_monitor(display);
	arg->items = (MilaMonitorInfo *)calloc((size_t)n, sizeof(MilaMonitorInfo));
	if (arg->items == NULL) {
		return;
	}
	int out = 0;
	for (int i = 0; i < n; i++) {
		GdkMonitor *mon = gdk_display_get_monitor(display, i);
		if (mon == NULL) {
			continue;
		}
		GdkRectangle r;
		gdk_monitor_get_workarea(mon, &r);
		if (r.width <= 0 || r.height <= 0) {
			gdk_monitor_get_geometry(mon, &r);
		}
		if (r.width <= 0 || r.height <= 0) {
			continue;
		}
		arg->items[out].x = r.x;
		arg->items[out].y = r.y;
		arg->items[out].width = r.width;
		arg->items[out].height = r.height;
		arg->items[out].primary = (mon == prim || gdk_monitor_is_primary(mon)) ? 1 : 0;
		out++;
	}
	arg->count = out;
}

typedef struct {
	const char *title;
	int flag;
	int ok;
} MilaWindowBoolArg;

static void milaSetFullscreenTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	if (arg->flag) {
		gtk_window_fullscreen(win);
	} else {
		gtk_window_unfullscreen(win);
	}
	arg->ok = 1;
}

static void milaSetTopmostTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	gtk_window_set_keep_above(win, arg->flag ? TRUE : FALSE);
	arg->ok = 1;
}

static void milaSetVisibilityTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	if (arg->flag) {
		gtk_widget_show(GTK_WIDGET(win));
		gtk_window_deiconify(win);
		gtk_window_present(win);
	} else {
		gtk_widget_hide(GTK_WIDGET(win));
	}
	arg->ok = 1;
}

static void milaIsVisibleTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		arg->ok = 1;
		arg->flag = 1;
		return;
	}
	arg->flag = gtk_widget_get_visible(GTK_WIDGET(win)) ? 1 : 0;
	arg->ok = 1;
}

typedef struct {
	const char *title;
	MilaWinGeom geom;
} MilaGeomArg;

static void milaGetGeomTask(void *raw) {
	MilaGeomArg *arg = (MilaGeomArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	gint x = 0, y = 0, w = 0, h = 0;
	gtk_window_get_position(win, &x, &y);
	gtk_window_get_size(win, &w, &h);
	arg->geom.x = (int)x;
	arg->geom.y = (int)y;
	arg->geom.width = (int)w;
	arg->geom.height = (int)h;
	arg->geom.maximized = gtk_window_is_maximized(win) ? 1 : 0;
	arg->geom.valid = (w > 0 && h > 0) ? 1 : 0;
}

static int milaHasSavedPip = 0;
static int milaSavedPipX = 0;
static int milaSavedPipY = 0;
static int milaSavedPipW = 0;
static int milaSavedPipH = 0;

static void milaSetPipTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	if (arg->flag) {
		gint cx = 0, cy = 0, cw = 0, ch = 0;
		gtk_window_get_position(win, &cx, &cy);
		gtk_window_get_size(win, &cw, &ch);
		if (cw > 600 && ch > 400) {
			milaSavedPipX = (int)cx;
			milaSavedPipY = (int)cy;
			milaSavedPipW = (int)cw;
			milaSavedPipH = (int)ch;
			milaHasSavedPip = 1;
		}
		if (gtk_window_is_maximized(win)) {
			gtk_window_unmaximize(win);
		}
		GdkRectangle work = {0, 0, 1280, 720};
		GdkDisplay *display = gtk_widget_get_display(GTK_WIDGET(win));
		GdkWindow *gdkWin = gtk_widget_get_window(GTK_WIDGET(win));
		if (display != NULL) {
			GdkMonitor *mon = gdkWin != NULL
				? gdk_display_get_monitor_at_window(display, gdkWin)
				: gdk_display_get_primary_monitor(display);
			if (mon == NULL && gdk_display_get_n_monitors(display) > 0) {
				mon = gdk_display_get_monitor(display, 0);
			}
			if (mon != NULL) {
				gdk_monitor_get_workarea(mon, &work);
				if (work.width <= 0 || work.height <= 0) {
					gdk_monitor_get_geometry(mon, &work);
				}
			}
		}
		int pipW = (work.width * 25) / 100;
		if (pipW < 420) {
			pipW = 420;
		} else if (pipW > 560) {
			pipW = 560;
		}
		int pipH = (pipW * 9) / 16;
		int posX = work.x + work.width - pipW - 24;
		int posY = work.y + work.height - pipH - 24;
		gtk_window_set_keep_above(win, TRUE);
		gtk_window_resize(win, pipW, pipH);
		gtk_window_move(win, posX, posY);
		arg->ok = 1;
		return;
	}

	gtk_window_set_keep_above(win, FALSE);
	if (milaHasSavedPip && milaSavedPipW > 0 && milaSavedPipH > 0) {
		gtk_window_resize(win, milaSavedPipW, milaSavedPipH);
		gtk_window_move(win, milaSavedPipX, milaSavedPipY);
		gtk_window_present(win);
	}
	arg->ok = 1;
}

static void milaStartDragTask(void *raw) {
	MilaWindowBoolArg *arg = (MilaWindowBoolArg *)raw;
	GtkWindow *win = milaFindWindow(arg->title);
	if (win == NULL) {
		return;
	}
	GdkDisplay *display = gtk_widget_get_display(GTK_WIDGET(win));
	if (display == NULL) {
		return;
	}
	GdkSeat *seat = gdk_display_get_default_seat(display);
	if (seat == NULL) {
		return;
	}
	GdkDevice *pointer = gdk_seat_get_pointer(seat);
	if (pointer == NULL) {
		return;
	}
	gint rx = 0, ry = 0;
	gdk_device_get_position(pointer, NULL, &rx, &ry);
	gtk_window_begin_move_drag(win, 1, rx, ry, GDK_CURRENT_TIME);
	arg->ok = 1;
}

void milaEnumMonitors(MilaEnumMonitorsArg *arg) {
	milaOnMainThread(milaEnumMonitorsTask, arg);
}

void milaSetFullscreen(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaSetFullscreenTask, arg);
}

void milaSetTopmost(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaSetTopmostTask, arg);
}

void milaSetPip(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaSetPipTask, arg);
}

void milaStartDrag(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaStartDragTask, arg);
}

void milaGetGeom(MilaGeomArg *arg) {
	milaOnMainThread(milaGetGeomTask, arg);
}

void milaSetVisibility(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaSetVisibilityTask, arg);
}

void milaIsVisible(MilaWindowBoolArg *arg) {
	milaOnMainThread(milaIsVisibleTask, arg);
}
*/
import "C"

import (
	"unsafe"
)

// Dimensions returns the primary monitor usable work area width and height.
func Dimensions() (int, int) {
	monitors := EnumMonitorBounds()
	for _, m := range monitors {
		if m.Primary && m.Width > 0 && m.Height > 0 {
			return m.Width, m.Height
		}
	}
	if len(monitors) > 0 && monitors[0].Width > 0 && monitors[0].Height > 0 {
		return monitors[0].Width, monitors[0].Height
	}
	return 1280, 720
}

// ThreeQuarterSize returns 3/4 of the primary monitor work area.
func ThreeQuarterSize() (int, int) {
	w, h := Dimensions()
	return (w * 3) / 4, (h * 3) / 4
}

// ClearWindowBlur is a no-op on Linux where GTK RGBA visuals provide native alpha transparency.
func ClearWindowBlur(_, _ string) bool {
	return true
}

// SetWindowFullscreen toggles native GTK fullscreen state.
func SetWindowFullscreen(_, title string, fullscreen bool) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	if fullscreen {
		arg.flag = 1
	}
	C.milaSetFullscreen(&arg)
	return arg.ok != 0
}

// SetWindowTopmost toggles GTK keep-above window state.
func SetWindowTopmost(_, title string, topmost bool) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	if topmost {
		arg.flag = 1
	}
	C.milaSetTopmost(&arg)
	return arg.ok != 0
}

// SetWindowPip toggles OS-level always-on-top 16:9 Picture-in-Picture bounds and restores previous geometry.
func SetWindowPip(_, title string, pip bool) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	if pip {
		arg.flag = 1
	}
	C.milaSetPip(&arg)
	return arg.ok != 0
}

// StartWindowDrag initiates a native GTK/WM window move drag from the current pointer position.
func StartWindowDrag(_, title string) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	C.milaStartDrag(&arg)
	return arg.ok != 0
}

// CurrentWindowGeometry reads current GTK window position, size, and maximize state.
func CurrentWindowGeometry(_, title string) (WindowGeometry, bool) {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaGeomArg{title: cTitle}
	C.milaGetGeom(&arg)
	if arg.geom.valid == 0 {
		return WindowGeometry{}, false
	}
	return NormalizeWindowGeometry(WindowGeometry{
		X:         int(arg.geom.x),
		Y:         int(arg.geom.y),
		Width:     int(arg.geom.width),
		Height:    int(arg.geom.height),
		Maximized: arg.geom.maximized != 0,
	})
}

// SetAppUserModelID is Windows-only and a no-op on Linux.
func SetAppUserModelID(_ string) bool {
	return true
}

// EnumMonitorBounds returns work-area coordinates for all currently attached GDK monitors.
func EnumMonitorBounds() []MonitorBounds {
	var arg C.MilaEnumMonitorsArg
	C.milaEnumMonitors(&arg)
	if arg.items != nil {
		defer C.free(unsafe.Pointer(arg.items))
	}
	if arg.count <= 0 || arg.items == nil {
		return []MonitorBounds{{X: 0, Y: 0, Width: 1280, Height: 720, Primary: true}}
	}
	raw := unsafe.Slice(arg.items, int(arg.count))
	out := make([]MonitorBounds, 0, len(raw))
	for _, m := range raw {
		out = append(out, MonitorBounds{
			X:       int(m.x),
			Y:       int(m.y),
			Width:   int(m.width),
			Height:  int(m.height),
			Primary: m.primary != 0,
		})
	}
	return out
}

// SetWindowVisibility toggles native GTK window visibility for tray hide/restore.
func SetWindowVisibility(_, title string, show bool) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	if show {
		arg.flag = 1
	}
	C.milaSetVisibility(&arg)
	return arg.ok != 0
}

// IsWindowCurrentlyVisible reports native GTK window visibility.
func IsWindowCurrentlyVisible(_, title string) bool {
	cTitle := C.CString(title)
	defer C.free(unsafe.Pointer(cTitle))
	arg := C.MilaWindowBoolArg{title: cTitle}
	C.milaIsVisible(&arg)
	if arg.ok == 0 {
		return true
	}
	return arg.flag != 0
}
