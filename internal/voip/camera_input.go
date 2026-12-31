package voip

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/evertonbazu/whats4/internal/misc"
)

var errNoCamera = errors.New("no camera found")

// cameraDeviceEnv names the camera to use instead of the default one: a
// DirectShow video device name.
const cameraDeviceEnv = "WHATS4_CAMERA_DEVICE"

// cameraInput builds the ffmpeg input arguments that read the local camera.
// It does not open the camera.
func cameraInput(ctx context.Context) ([]string, error) {
	device := strings.TrimSpace(os.Getenv(cameraDeviceEnv))
	size := fmt.Sprintf("%dx%d", cameraWidth, cameraHeight)
	if device == "" {
		// DirectShow has no name for "the default camera".
		// ffmpeg always fails on the dummy input after listing.
		out, err := misc.FFmpegCommand(ctx, "-hide_banner", "-list_devices", "true", "-f", "dshow", "-i", "dummy").CombinedOutput()
		if device = pickDshowCamera(string(out)); device == "" {
			if len(out) == 0 && err != nil {
				return nil, fmt.Errorf("list cameras: %w", err)
			}
			return nil, errNoCamera
		}
	}
	return []string{"-f", "dshow", "-video_size", size, "-i", "video=" + device}, nil
}

// pickDshowCamera chooses a camera from what ffmpeg prints for
// `-list_devices true -f dshow -i dummy`, or returns "". Real devices come
// before virtual cameras, which often register themselves first.
func pickDshowCamera(list string) string {
	cameras := parseDshowCameras(list)
	for _, c := range cameras {
		if strings.HasPrefix(c, "@device_pnp_") {
			return c
		}
	}
	if len(cameras) > 0 {
		return cameras[0]
	}
	return ""
}

// parseDshowCameras returns the video devices in ffmpeg's DirectShow device
// list, each by its alternative name if it has one: that name is unique and
// has no colon, which would end a device name in ffmpeg's input syntax.
//
//	[dshow @ 0000] "HD Webcam" (video)
//	[dshow @ 0000]   Alternative name "@device_pnp_\\?\usb#vid_..."
//	[dshow @ 0000] "Microphone (HD Webcam)" (audio)
//
// FFmpeg before 5 prints "DirectShow video devices" and "DirectShow audio
// devices" as headings instead of the kind behind each name.
func parseDshowCameras(list string) []string {
	var cameras []string
	heading, inCamera := false, false
	for line := range strings.Lines(list) {
		_, text, ok := strings.Cut(line, "] ")
		if !ok {
			continue
		}
		text = strings.TrimSpace(text)
		if alt, ok := strings.CutPrefix(text, "Alternative name "); ok {
			if alt = strings.Trim(alt, `"`); inCamera && alt != "" {
				cameras[len(cameras)-1] = alt
			}
			inCamera = false
			continue
		}
		inCamera = false
		if strings.HasPrefix(text, "DirectShow ") {
			heading = strings.HasPrefix(text, "DirectShow video devices")
			continue
		}
		end := strings.LastIndexByte(text, '"')
		if !strings.HasPrefix(text, `"`) || end < 2 {
			continue
		}
		kind := strings.TrimSpace(text[end+1:])
		if inCamera = strings.Contains(kind, "video") || kind == "" && heading; inCamera {
			cameras = append(cameras, text[1:end])
		}
	}
	return cameras
}

// cameraProblem reduces ffmpeg's error output to its last line for the log.
// Apart from a device path, the name of a device is left out: it can hold
// the name of its owner ("Anna's iPhone Camera").
func cameraProblem(stderr string, input []string) string {
	last := ""
	for line := range strings.Lines(stderr) {
		if line = strings.TrimSpace(line); line != "" {
			last = line
		}
	}
	if len(input) > 0 {
		device := input[len(input)-1]
		if !strings.HasPrefix(device, "/dev/") {
			last = strings.ReplaceAll(last, device, "<camera>")
			if _, name, ok := strings.Cut(device, "="); ok && name != "" {
				last = strings.ReplaceAll(last, name, "<camera>")
			}
		}
	}
	return last
}

// CapturePhoto opens the default camera for one frame only. Nothing is
// written to disk. The profile editor previews the picture before saving.
func CapturePhoto(ctx context.Context) ([]byte, error) {
	args, err := cameraInput(ctx)
	if err != nil {
		return nil, err
	}
	args = append(args, "-frames:v", "1", "-an", "-f", "image2pipe", "-c:v", "mjpeg", "-q:v", "2", "pipe:1")
	return misc.FFmpegCommand(ctx, args...).Output()
}
