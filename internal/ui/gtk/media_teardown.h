/* Closing GTK's GStreamer media files safely: see media_teardown.c. */
#ifndef WHATS4_MEDIA_TEARDOWN_H
#define WHATS4_MEDIA_TEARDOWN_H

#include <stdint.h>
#include <glib.h>

enum { WHATS4_PLAY_POLL_MS = 25 };

/* Lookup paths of the GStreamer functions (whats4_gst_lookup_path). */
enum { WHATS4_GST_UNRESOLVED = 0, WHATS4_GST_GLOBAL = 1, WHATS4_GST_LIBRARIES = 2 };

/* Test lookup modes (whats4_gst_lookup_reset). */
enum { WHATS4_LOOKUP_NORMAL = 0, WHATS4_LOOKUP_NO_GLOBAL = 1, WHATS4_LOOKUP_NONE = 2 };

int whats4_media_file_clear(uintptr_t mf_ptr);
int whats4_media_file_guardable(uintptr_t mf_ptr);
int whats4_media_file_set_rate(uintptr_t mf_ptr, double rate);
double whats4_media_file_get_rate(uintptr_t mf_ptr);

int whats4_play_drains_pending(void);
int whats4_play_offthread_disposals(void);
int whats4_play_abandoned_count(void);
int whats4_play_guarded_count(void);
void whats4_play_drain_states(guint stuck_polls, int *settling, int *stuck, int *quiet);

/* Tests. */
void whats4_gst_lookup_reset(int mode, int layout_skew);
int whats4_gst_lookup_path(void);
int whats4_unguarded_logs(void);

#endif
