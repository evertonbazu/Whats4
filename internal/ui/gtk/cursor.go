package gtkui

// Pointer (hand) cursor on clickable widgets. GTK 4 gives buttons, rows
// and switches the default arrow; the app wants the hand on every
// clickable control (as the web UI does) without a call at each of the
// many places that build one. One GObject emission hook, installed once:
// GtkWidget::map gives a widget with no cursor of its own the shared
// "pointer" cursor when it is clickable (whats4_clickable): buttons of any
// kind (GtkButton subclasses: toggle, link, the inner buttons of
// GtkMenuButton and GtkDropDown), popover menu items (GtkModelButton,
// private: CSS name "modelbutton"), GtkCheckButton (also radio),
// GtkSwitch, activatable GtkListBoxRows of a list box with a
// "row-activated" handler, rows of single-click-activate GtkListView/
// GtkGridView, and widgets marked with pointerCursor (custom click areas:
// gestures on boxes or pictures).
//
// Sensitivity needs nothing: GTK shows the cursor of the widget picked
// under the pointer (or of its nearest ancestor with one), and an
// insensitive widget is never picked (gtk_widget_can_be_picked), so a
// disabled Send button shows its parent's arrow.
//
// Only the shared cursor is ever removed: a cursor a widget set itself
// (text views and entries set "text", rich-text links, the lightbox
// zoom) is never touched. Setting a cursor does not queue a redraw (it
// changes the surface cursor only while the pointer is over the widget),
// so idle frames are unaffected. A widget that changes between clickable
// and not after it was mapped goes through a setter: setListItemActivatable
// (rows of single-click lists; the row's "activatable" property cannot be
// read), setListBoxRowActivatable (list box rows refilled in place) or
// setPointerCursor (custom click areas).

// #cgo pkg-config: gtk4
// #include <stdint.h>
// #include <gtk/gtk.h>
//
// static GdkCursor *whats4_hand;   /* the shared "pointer" cursor */
// static GdkCursor *whats4_arrow;  /* "default": a row that is not activatable */
// static GQuark whats4_mark;       /* pointerCursor's mark */
// static guint whats4_row_activated;
// static int whats4_installs;
//
// static void whats4_cursor_init(void) {
// 	if (whats4_hand != NULL) return;
// 	whats4_hand = gdk_cursor_new_from_name("pointer", NULL);
// 	whats4_arrow = gdk_cursor_new_from_name("default", NULL);
// 	whats4_mark = g_quark_from_static_string("whats4-pointer-cursor");
// 	g_type_class_ref(GTK_TYPE_LIST_BOX); /* kept: the signal id below */
// 	whats4_row_activated = g_signal_lookup("row-activated", GTK_TYPE_LIST_BOX);
// }
//
// static gboolean whats4_clickable(GtkWidget *w) {
// 	if (GTK_IS_BUTTON(w) || GTK_IS_CHECK_BUTTON(w) || GTK_IS_SWITCH(w))
// 		return TRUE;
// 	if (g_object_get_qdata(G_OBJECT(w), whats4_mark) != NULL)
// 		return TRUE;
// 	const char *css = gtk_widget_get_css_name(w);
// 	if (g_strcmp0(css, "modelbutton") == 0)
// 		return TRUE;
// 	GtkWidget *parent = gtk_widget_get_parent(w);
// 	if (GTK_IS_LIST_BOX_ROW(w))
// 		return gtk_list_box_row_get_activatable(GTK_LIST_BOX_ROW(w)) && GTK_IS_LIST_BOX(parent) &&
// 			g_signal_has_handler_pending(parent, whats4_row_activated, 0, FALSE);
// 	if (GTK_IS_LIST_VIEW(parent) && g_strcmp0(css, "row") == 0)
// 		return gtk_list_view_get_single_click_activate(GTK_LIST_VIEW(parent));
// 	if (GTK_IS_GRID_VIEW(parent) && g_strcmp0(css, "child") == 0)
// 		return gtk_grid_view_get_single_click_activate(GTK_GRID_VIEW(parent));
// 	return FALSE;
// }
//
// /* whats4_cursor_apply gives w the hand when it is clickable with no cursor
//  * of its own. */
// static void whats4_cursor_apply(GtkWidget *w) {
// 	if (gtk_widget_get_cursor(w) == NULL && whats4_clickable(w))
// 		gtk_widget_set_cursor(w, whats4_hand);
// }
//
// /* whats4_cursor_drop takes the shared hand off w (its own cursor stays). */
// static void whats4_cursor_drop(GtkWidget *w) {
// 	if (gtk_widget_get_cursor(w) == whats4_hand) gtk_widget_set_cursor(w, NULL);
// }
//
// static gboolean whats4_on_map(GSignalInvocationHint *hint, guint n, const GValue *params, gpointer data) {
// 	GObject *obj = n > 0 ? g_value_get_object(&params[0]) : NULL;
// 	if (GTK_IS_WIDGET(obj)) whats4_cursor_apply(GTK_WIDGET(obj));
// 	return TRUE; /* stay installed */
// }
//
// static int whats4_cursor_install(void) {
// 	if (whats4_installs > 0) return 0;
// 	whats4_cursor_init();
// 	g_type_class_ref(GTK_TYPE_WIDGET); /* kept, as the hook */
// 	g_signal_add_emission_hook(g_signal_lookup("map", GTK_TYPE_WIDGET), 0, whats4_on_map, NULL, NULL);
// 	whats4_installs++;
// 	return 1;
// }
//
// static int whats4_cursor_installs(void) { return whats4_installs; }
//
// /* whats4_cursor_mark marks w as a click area (on) and gives it the hand,
//  * or unmarks it and takes the hand back (off). */
// static void whats4_cursor_mark(uintptr_t p, gboolean on) {
// 	whats4_cursor_init();
// 	GtkWidget *w = GTK_WIDGET((gpointer)p);
// 	if (!on) {
// 		g_object_set_qdata(G_OBJECT(w), whats4_mark, NULL);
// 		whats4_cursor_drop(w);
// 		return;
// 	}
// 	g_object_set_qdata(G_OBJECT(w), whats4_mark, GINT_TO_POINTER(1));
// 	if (gtk_widget_get_cursor(w) == whats4_arrow) gtk_widget_set_cursor(w, NULL);
// 	whats4_cursor_apply(w);
// }
//
// /* whats4_cursor_row sets a list box row's activatable flag and its hand. */
// static void whats4_cursor_row(uintptr_t p, gboolean on) {
// 	whats4_cursor_init();
// 	GtkListBoxRow *row = GTK_LIST_BOX_ROW((gpointer)p);
// 	gtk_list_box_row_set_activatable(row, on);
// 	if (on) whats4_cursor_apply(GTK_WIDGET(row));
// 	else whats4_cursor_drop(GTK_WIDGET(row));
// }
//
// /* whats4_cursor_item sets a list item's activatable flag and its row's
//  * cursor. Done in C: a Go wrapper of the row (GtkListItemWidget) would
//  * hold a reference that delays the row's dispose, and with it the
//  * factory's unbind/teardown, until the Go GC runs. */
// static void whats4_cursor_item(uintptr_t p, gboolean on) {
// 	whats4_cursor_init();
// 	GtkListItem *item = GTK_LIST_ITEM((gpointer)p);
// 	gtk_list_item_set_activatable(item, on);
// 	GtkWidget *child = gtk_list_item_get_child(item);
// 	GtkWidget *w = child != NULL ? gtk_widget_get_parent(child) : NULL;
// 	if (w == NULL) return;
// 	GdkCursor *cur = gtk_widget_get_cursor(w);
// 	if (!on) {
// 		if (cur == NULL || cur == whats4_hand) gtk_widget_set_cursor(w, whats4_arrow);
// 		return;
// 	}
// 	if (cur == whats4_arrow) gtk_widget_set_cursor(w, NULL);
// 	whats4_cursor_apply(w);
// }
//
// static void whats4_cursor_apply_ptr(uintptr_t p) {
// 	whats4_cursor_init();
// 	whats4_cursor_apply(GTK_WIDGET((gpointer)p));
// }
import "C"

import (
	"runtime"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// installPointerCursors installs the cursor hooks (once per process; it
// reports whether this call installed them). Main thread, after GTK init.
func installPointerCursors() bool { return C.whats4_cursor_install() == 1 }

// pointerCursorInstalls is how many times the hooks were installed.
func pointerCursorInstalls() int { return int(C.whats4_cursor_installs()) }

// pointerCursor marks w as clickable (a custom click area: a gesture on a
// box or picture) and gives it the hand.
func pointerCursor(w gtk.Widgetter) { setPointerCursor(w, true) }

// setPointerCursor marks w as a click area with the hand (on) or unmarks
// it and takes the hand back (off: a click would do nothing). A cursor w
// set itself stays either way.
func setPointerCursor(w gtk.Widgetter, on bool) {
	if w == nil {
		return
	}
	bw := gtk.BaseWidget(w)
	C.whats4_cursor_mark(C.uintptr_t(coreglib.InternObject(bw).Native()), C.gboolean(boolInt(on)))
	runtime.KeepAlive(bw)
}

// setListBoxRowActivatable sets row's activatable flag and its hand: the
// map hook reads the flag only when the row is mapped, so a row refilled
// in place (another member, now ourselves) would keep a stale cursor.
func setListBoxRowActivatable(row *gtk.ListBoxRow, on bool) {
	C.whats4_cursor_row(C.uintptr_t(coreglib.InternObject(row).Native()), C.gboolean(boolInt(on)))
	runtime.KeepAlive(row)
}

// setListItemActivatable sets item's activatable flag and its row's
// cursor: in a single-click-activate list only activatable rows get the
// hand (the hooks cannot read a row's flag). The row is never wrapped in
// Go (see whats4_cursor_item).
func setListItemActivatable(item *gtk.ListItem, on bool) {
	C.whats4_cursor_item(C.uintptr_t(coreglib.InternObject(item).Native()), C.gboolean(boolInt(on)))
	runtime.KeepAlive(item)
}

// applyPointerCursor runs the map hook's rule on w (tests: widgets that
// are never mapped, such as the items of a closed popover menu).
func applyPointerCursor(w gtk.Widgetter) {
	bw := gtk.BaseWidget(w)
	C.whats4_cursor_apply_ptr(C.uintptr_t(coreglib.InternObject(bw).Native()))
	runtime.KeepAlive(bw)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
