/*
 * Bamboo - A Vietnamese Input method editor
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <http://www.gnu.org/licenses/>.
 *
 */

/*
 * Counts mouse button presses on the X server (X11, or XWayland for X
 * applications on Wayland) with the RECORD extension. Recording only
 * observes: nothing is grabbed, so the pointer works as usual, and motion
 * events are not recorded.
 */

#include <pthread.h>
#include <X11/Xlib.h>
#include <X11/Xproto.h>
#include <X11/extensions/record.h>

static unsigned int mouse_clicks = 0;
static int recording_started = 0;

static void on_recorded(XPointer closure, XRecordInterceptData *d)
{
	(void)closure;
	if (d->category == XRecordFromServer && d->data != NULL && d->data_len > 0) {
		const unsigned char *event = d->data;
		int type = event[0] & 0x7f;
		int button = event[1];
		/* Left, middle and right buttons; 4 to 7 are the scroll wheel. */
		if (type == ButtonPress && button >= 1 && button <= 3) {
			__atomic_add_fetch(&mouse_clicks, 1, __ATOMIC_RELAXED);
		}
	}
	XRecordFreeData(d);
}

static void *record_clicks(void *arg)
{
	(void)arg;
	Display *ctrl = XOpenDisplay(NULL);
	Display *data = XOpenDisplay(NULL);
	XRecordRange *range = NULL;
	XRecordContext context = 0;
	int major, minor;

	if (ctrl == NULL || data == NULL || !XRecordQueryVersion(ctrl, &major, &minor)) {
		goto out;
	}
	/* The context must exist on the server before data enables it. */
	XSynchronize(ctrl, True);
	range = XRecordAllocRange();
	if (range == NULL) {
		goto out;
	}
	range->device_events.first = ButtonPress;
	range->device_events.last = ButtonPress;
	XRecordClientSpec clients = XRecordAllClients;
	context = XRecordCreateContext(ctrl, 0, &clients, 1, &range, 1);
	if (context == 0) {
		goto out;
	}
	/* Blocks for as long as the X server runs. */
	XRecordEnableContext(data, context, on_recorded, NULL);

out:
	if (context != 0) {
		XRecordFreeContext(ctrl, context);
	}
	if (range != NULL) {
		XFree(range);
	}
	if (data != NULL) {
		XCloseDisplay(data);
	}
	if (ctrl != NULL) {
		XCloseDisplay(ctrl);
	}
	return NULL;
}

/* Starts counting clicks in a background thread, once. */
void x11StartClickRecording(void)
{
	if (__atomic_exchange_n(&recording_started, 1, __ATOMIC_SEQ_CST)) {
		return;
	}
	pthread_t thread;
	if (pthread_create(&thread, NULL, record_clicks, NULL) == 0) {
		pthread_detach(thread);
	}
}

/* The number of clicks counted so far. */
unsigned int x11MouseClicks(void)
{
	return __atomic_load_n(&mouse_clicks, __ATOMIC_RELAXED);
}
