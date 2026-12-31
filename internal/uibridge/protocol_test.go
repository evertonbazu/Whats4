package uibridge

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/evertonbazu/whats4/internal/model"
)

func TestProjectPairingQR(t *testing.T) {
	frame := project(model.Event{Type: model.EventQR, QR: "2@fake-qr-1"})
	data, ok := frame.Data.([]byte)
	if frame.Event != "qr" || !ok {
		t.Fatalf("QR event = %q, data type %T", frame.Event, frame.Data)
	}
	image, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if image.Bounds().Dx() != 320 || image.Bounds().Dy() != 320 {
		t.Fatalf("QR bounds = %v", image.Bounds())
	}
}
