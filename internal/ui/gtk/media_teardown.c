/* Closing GTK's GStreamer media files without aborting the process.
 *
 * whats4_media_file_clear works around a GStreamer bug (GstPlay <= 1.28.8;
 * upstream b8b17c94 "play: solve crash during dispose" fixes only part of
 * it) that GTK's GStreamer media file triggers when it is closed
 * (gtk_media_file_clear, or dispose): GTK disposes its signal adapter
 * (which sets GstPlay's API bus flushing), asks the GstPlay to stop and
 * drops its reference at once. That is the last reference only when no
 * other thread holds a transient one at that moment, but the GstPlay
 * thread holds one for every API-bus message it builds (preroll, position
 * ticks, the stop GTK just requested) and streaming threads take one in
 * GstPlay's property getters (pulsesink's notify::mute calls
 * gst_play_get_mute). Whoever drops the last reference runs
 * gst_play_dispose, which joins the GstPlay thread:
 *   - on the GstPlay thread itself (a message dropped by the flushing bus)
 *     it does not join, and gst_play_finalize clears the mutex that thread
 *     still holds: "g_mutex_clear() called on uninitialised or locked
 *     mutex", abort (or a use-after-free, SIGSEGV);
 *   - on a streaming thread it joins the GstPlay thread, which is waiting
 *     for that streaming thread to stop: deadlock, the pipeline leaks.
 *
 * The helper keeps its own reference across the close and turns flushing
 * off again (the GstPlay thread then queues messages instead of dropping
 * them; a main-context watch drains them). It drops its reference on the
 * main thread only once the GstPlay is quiet: the pipeline has stopped
 * (READY or NULL, no state change pending, so no streaming thread is
 * left), the bus is empty and nobody else holds a reference. Then the
 * last reference is dropped on the main thread, where dispose joins an
 * idle GstPlay thread. A pipeline that never stops (a GStreamer deadlock)
 * is left alone after WHATS4_PLAY_PATIENCE_POLLS instead of freezing the UI.
 *
 * GtkGstMediaFile keeps its GstPlay private: it is the first of five
 * pointers after the public GtkMediaFile instance (GTK 4.24.1
 * gtk/media/gtkgstmediafile.c: play, play_adapter, paintable, playbin,
 * src). The pointer is read only when the media file's type is
 * GtkGstMediaFile (GtkGstMediaFileBuiltin when built into libgtk, as in
 * 4.24), its instance size is that layout's and the field holds a GstPlay
 * instance. The gst functions are looked up at run time, so nothing new is
 * linked: in the global namespace when GTK links GStreamer (Arch's
 * libgtk-4), else in the already loaded GStreamer libraries (a GTK media
 * module opened with G_MODULE_BIND_LOCAL, as Debian's
 * libgtk-4-media-gstreamer; it loads late, so the lookup is retried on
 * every GtkGstMediaFile until it succeeds). Anything else falls back to a
 * plain gtk_media_file_clear, logged once.
 */

#define _GNU_SOURCE
#ifdef _WIN32
#include <windows.h>
#else
#include <dlfcn.h>
#endif
#include <gtk/gtk.h>

#include "media_teardown.h"

/* GStreamer (enum values from gstelement.h). */
enum { WHATS4_GST_STATE_READY = 2, WHATS4_GST_STATE_CHANGE_SUCCESS = 1 };

enum { WHATS4_PLAY_PATIENCE_POLLS = 60 * 1000 / WHATS4_PLAY_POLL_MS }; /* a minute */

/* GtkGstMediaFile (GTK 4.24.1): GtkMediaFile + five pointers. */
enum { WHATS4_GST_MEDIA_FILE_POINTERS = 5 };

static gpointer (*whats4_gst_play_get_message_bus)(gpointer play);
static gpointer (*whats4_gst_play_get_pipeline)(gpointer play);
static void (*whats4_gst_play_set_rate)(gpointer play, double rate);
static double (*whats4_gst_play_get_rate)(gpointer play);
static void (*whats4_gst_bus_set_flushing)(gpointer bus, gboolean flushing);
static gboolean (*whats4_gst_bus_have_pending)(gpointer bus);
static GSource *(*whats4_gst_bus_create_watch)(gpointer bus);
static int (*whats4_gst_element_get_state)(gpointer element, int *state, int *pending, guint64 timeout);

static int whats4_lookup_mode = WHATS4_LOOKUP_NORMAL;
static void *whats4_play_lib, *whats4_gst_lib; /* open handles (WHATS4_GST_LIBRARIES) */
static int whats4_lookup_path = WHATS4_GST_UNRESOLVED;
static int whats4_layout_skew; /* tests: added to the expected instance size */
static gboolean whats4_unguarded_logged;
static int whats4_unguarded_log_count;

/* Resolve only libraries already loaded by the GTK media backend. */
#ifdef _WIN32
static void *whats4_loaded(const char *name) {
	HMODULE module = NULL;
	return GetModuleHandleExA(0, name, &module) ? module : NULL;
}
#define whats4_symbol(handle, name) ((gpointer)GetProcAddress((HMODULE)(handle), name))
#define whats4_close(handle) FreeLibrary((HMODULE)(handle))
#else
#define whats4_symbol dlsym
#define whats4_close dlclose
#endif

/* Assigns the gst functions found through play_lib (libgstplay) and
 * gst_lib (libgstreamer); all or nothing. */
static gboolean whats4_gst_resolve_with(void *play_lib, void *gst_lib) {
	gpointer get_bus = whats4_symbol(play_lib, "gst_play_get_message_bus");
	gpointer get_pipeline = whats4_symbol(play_lib, "gst_play_get_pipeline");
	gpointer set_rate = whats4_symbol(play_lib, "gst_play_set_rate");
	gpointer get_rate = whats4_symbol(play_lib, "gst_play_get_rate");
	gpointer set_flushing = whats4_symbol(gst_lib, "gst_bus_set_flushing");
	gpointer have_pending = whats4_symbol(gst_lib, "gst_bus_have_pending");
	gpointer create_watch = whats4_symbol(gst_lib, "gst_bus_create_watch");
	gpointer get_state = whats4_symbol(gst_lib, "gst_element_get_state");
	if (!get_bus || !get_pipeline || !set_flushing || !have_pending || !create_watch || !get_state) return FALSE;
	whats4_gst_play_get_message_bus = get_bus;
	whats4_gst_play_get_pipeline = get_pipeline;
	whats4_gst_play_set_rate = set_rate;
	whats4_gst_play_get_rate = get_rate;
	whats4_gst_bus_set_flushing = set_flushing;
	whats4_gst_bus_have_pending = have_pending;
	whats4_gst_bus_create_watch = create_watch;
	whats4_gst_element_get_state = get_state;
	return TRUE;
}

/* Finds the gst functions (retried until it succeeds: the GStreamer
 * libraries may be loaded later, with the GTK media module). */
static gboolean whats4_gst_resolved(void) {
	if (whats4_lookup_path != WHATS4_GST_UNRESOLVED) return TRUE;
	if (whats4_lookup_mode == WHATS4_LOOKUP_NONE) return FALSE;
#ifdef _WIN32
	void *play_lib = whats4_loaded("libgstplay-1.0-0.dll");
	void *gst_lib = whats4_loaded("libgstreamer-1.0-0.dll");
#else
	if (whats4_lookup_mode == WHATS4_LOOKUP_NORMAL && whats4_gst_resolve_with(RTLD_DEFAULT, RTLD_DEFAULT)) {
		whats4_lookup_path = WHATS4_GST_GLOBAL;
		return TRUE;
	}
#ifdef __APPLE__
	void *play_lib = dlopen("libgstplay-1.0.0.dylib", RTLD_NOLOAD | RTLD_LAZY);
	void *gst_lib = dlopen("libgstreamer-1.0.0.dylib", RTLD_NOLOAD | RTLD_LAZY);
#else
	void *play_lib = dlopen("libgstplay-1.0.so.0", RTLD_NOLOAD | RTLD_LAZY);
	void *gst_lib = dlopen("libgstreamer-1.0.so.0", RTLD_NOLOAD | RTLD_LAZY);
#endif
#endif
	if (play_lib && gst_lib && whats4_gst_resolve_with(play_lib, gst_lib)) {
		whats4_lookup_path = WHATS4_GST_LIBRARIES; /* the handles stay open */
		whats4_play_lib = play_lib;
		whats4_gst_lib = gst_lib;
		return TRUE;
	}
	if (play_lib) whats4_close(play_lib);
	if (gst_lib) whats4_close(gst_lib);
	return FALSE;
}

static void whats4_log_unguarded(const char *why) {
	if (whats4_unguarded_logged) return;
	whats4_unguarded_logged = TRUE;
	whats4_unguarded_log_count++;
	g_message("media: closing GStreamer media files unguarded (%s); a GStreamer bug may abort the app", why);
}

static gboolean whats4_is_gst_media_file(GtkMediaFile *mf) {
	const char *name = G_OBJECT_TYPE_NAME(mf);
	return g_strcmp0(name, "GtkGstMediaFile") == 0 || g_strcmp0(name, "GtkGstMediaFileBuiltin") == 0;
}

/* The GstPlay of an open GtkGstMediaFile that can be guarded, else NULL
 * (logged once when a GtkGstMediaFile cannot be guarded). */
static gpointer whats4_media_file_play(GtkMediaFile *mf) {
	if (!whats4_is_gst_media_file(mf)) return NULL;
	GTypeQuery q;
	g_type_query(G_OBJECT_TYPE(mf), &q);
	if (q.instance_size != sizeof(GtkMediaFile) + WHATS4_GST_MEDIA_FILE_POINTERS * sizeof(gpointer) + whats4_layout_skew) {
		whats4_log_unguarded("unknown GtkGstMediaFile layout");
		return NULL;
	}
	if (!whats4_gst_resolved()) {
		whats4_log_unguarded("GStreamer functions not found");
		return NULL;
	}
	gpointer play = *(gpointer *)((guint8 *)mf + sizeof(GtkMediaFile));
	if (play == NULL) return NULL; /* not open */
	GType play_type = g_type_from_name("GstPlay");
	if (play_type == 0 || !G_TYPE_CHECK_INSTANCE_TYPE(play, play_type)) {
		whats4_log_unguarded("no GstPlay where expected");
		return NULL;
	}
	return play;
}

static int whats4_play_drains;         /* guarded GstPlays not cleaned up yet */
static int whats4_play_offthread_gone; /* finalized outside the main context */
static int whats4_play_abandoned;      /* never stopped: left alone */
static int whats4_play_guarded;        /* guarded closes, ever */
static GList *whats4_drain_list;       /* pending drains (main thread) */

typedef struct {
	gpointer play; /* our reference, until the GstPlay is quiet */
	gpointer bus;
	GSource *watch; /* NULL: the bus could not be watched, it stays flushing */
	guint polls;
} whats4_play_drain;

/* GstBusFunc: the source unrefs the message (and so its GstPlay
 * reference) on the main context. */
static gboolean whats4_drop_play_message(gpointer bus, gpointer message, gpointer data) {
	return G_SOURCE_CONTINUE;
}

/* Frees d; main thread. */
static gboolean whats4_play_cleanup(gpointer data) {
	whats4_play_drain *d = data;
	whats4_drain_list = g_list_remove(whats4_drain_list, d);
	if (d->watch != NULL) {
		g_source_destroy(d->watch);
		g_source_unref(d->watch);
	}
	g_object_unref(d->bus);
	g_free(d);
	g_atomic_int_add(&whats4_play_drains, -1);
	return G_SOURCE_REMOVE;
}

/* Weak notify: the GstPlay is being disposed. The main thread does that
 * from the poll or the drain watch, both dispatched by the default main
 * context (which it then owns); anywhere else is the bug this guards
 * against: counted, and the cleanup is left to the main context. */
static void whats4_play_gone(gpointer data, GObject *play) {
	if (g_main_context_is_owner(g_main_context_default())) {
		whats4_play_cleanup(data);
		return;
	}
	g_atomic_int_inc(&whats4_play_offthread_gone);
	g_idle_add_full(G_PRIORITY_DEFAULT, whats4_play_cleanup, data, NULL);
}

/* The pipeline has stopped, nothing is queued and ours is the only
 * reference: no other thread can drop the last one. */
static gboolean whats4_play_quiet(whats4_play_drain *d) {
	gpointer pipeline = whats4_gst_play_get_pipeline(d->play);
	if (pipeline != NULL) {
		int state = 0, pending = 0;
		int ret = whats4_gst_element_get_state(pipeline, &state, &pending, 0);
		g_object_unref(pipeline); /* the GstPlay keeps its own */
		if (ret != WHATS4_GST_STATE_CHANGE_SUCCESS || state > WHATS4_GST_STATE_READY || pending != 0) return FALSE;
	}
	return !whats4_gst_bus_have_pending(d->bus) && g_atomic_int_get(&G_OBJECT(d->play)->ref_count) == 1;
}

static gboolean whats4_play_poll(gpointer data) {
	whats4_play_drain *d = data;
	if (!whats4_play_quiet(d)) {
		if (++d->polls < WHATS4_PLAY_PATIENCE_POLLS) return G_SOURCE_CONTINUE;
		g_atomic_int_inc(&whats4_play_abandoned);
		g_message("media: a GStreamer pipeline did not stop; leaving it alone");
		return G_SOURCE_REMOVE;
	}
	gpointer play = d->play;
	d->play = NULL;
	g_object_unref(play); /* may finalize it (whats4_play_gone frees d) */
	return G_SOURCE_REMOVE;
}

int whats4_media_file_guardable(uintptr_t mf_ptr) {
	return whats4_media_file_play(GTK_MEDIA_FILE((gpointer)mf_ptr)) != NULL;
}

/* shortcut: speed needs GTK's known GstPlay layout, upgrade when GTK exposes playback rate. */
int whats4_media_file_set_rate(uintptr_t mf_ptr, double rate) {
	gpointer play = whats4_media_file_play(GTK_MEDIA_FILE((gpointer)mf_ptr));
	if (!play || !whats4_gst_play_set_rate) return 0;
	whats4_gst_play_set_rate(play, rate);
	return 1;
}

double whats4_media_file_get_rate(uintptr_t mf_ptr) {
	gpointer play = whats4_media_file_play(GTK_MEDIA_FILE((gpointer)mf_ptr));
	return play && whats4_gst_play_get_rate ? whats4_gst_play_get_rate(play) : 0;
}

/* Closes mf; 1 when its GstPlay was guarded. Main thread only. */
int whats4_media_file_clear(uintptr_t mf_ptr) {
	GtkMediaFile *mf = GTK_MEDIA_FILE((gpointer)mf_ptr);
	gpointer play = whats4_media_file_play(mf);
	gpointer bus = play ? whats4_gst_play_get_message_bus(play) : NULL;
	if (bus == NULL) {
		gtk_media_file_clear(mf);
		return 0;
	}
	whats4_play_drain *d = g_new0(whats4_play_drain, 1);
	d->play = g_object_ref(play);
	d->bus = bus;
	gtk_media_file_clear(mf);
	d->watch = whats4_gst_bus_create_watch(bus);
	if (d->watch != NULL) {
		/* Only with a watch to drain it: a flushing bus stays empty. */
		whats4_gst_bus_set_flushing(bus, FALSE);
		g_source_set_callback(d->watch, (GSourceFunc)whats4_drop_play_message, NULL, NULL);
		g_source_attach(d->watch, NULL);
	}
	g_atomic_int_inc(&whats4_play_drains);
	g_atomic_int_inc(&whats4_play_guarded);
	whats4_drain_list = g_list_prepend(whats4_drain_list, d);
	g_object_weak_ref(G_OBJECT(play), whats4_play_gone, d);
	g_timeout_add(WHATS4_PLAY_POLL_MS, whats4_play_poll, d);
	return 1;
}

int whats4_play_drains_pending(void) { return g_atomic_int_get(&whats4_play_drains); }
int whats4_play_offthread_disposals(void) { return g_atomic_int_get(&whats4_play_offthread_gone); }
int whats4_play_abandoned_count(void) { return g_atomic_int_get(&whats4_play_abandoned); }
int whats4_play_guarded_count(void) { return g_atomic_int_get(&whats4_play_guarded); }

/* Pending drains: settling (released, or stopping for less than
 * stuck_polls), stuck (still stopping) and stuck but quiet (a bug: the
 * poll would have released it). Tests; main thread. */
void whats4_play_drain_states(guint stuck_polls, int *settling, int *stuck, int *quiet) {
	*settling = *stuck = *quiet = 0;
	for (GList *l = whats4_drain_list; l != NULL; l = l->next) {
		whats4_play_drain *d = l->data;
		if (d->play == NULL || d->polls < stuck_polls) {
			(*settling)++;
		} else {
			(*stuck)++;
			if (whats4_play_quiet(d)) (*quiet)++;
		}
	}
}

/* Tests: forget the lookup and the log-once flag; mode restricts where
 * the gst functions are looked up, layout_skew offsets the expected
 * GtkGstMediaFile instance size. */
void whats4_gst_lookup_reset(int mode, int layout_skew) {
	if (whats4_play_lib) whats4_close(whats4_play_lib);
	if (whats4_gst_lib) whats4_close(whats4_gst_lib);
	whats4_play_lib = whats4_gst_lib = NULL;
	whats4_lookup_mode = mode;
	whats4_lookup_path = WHATS4_GST_UNRESOLVED;
	whats4_layout_skew = layout_skew;
	whats4_unguarded_logged = FALSE;
	whats4_unguarded_log_count = 0;
}

int whats4_gst_lookup_path(void) { return whats4_lookup_path; }
int whats4_unguarded_logs(void) { return whats4_unguarded_log_count; }
