package render

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	r := New(80, 24, ModeColor)
	if r.Cols != 80 || r.Rows != 24 || r.Mode != ModeColor {
		t.Errorf("New(80, 24, ModeColor) = %+v, want cols=80 rows=24 mode=color", r)
	}

	r2 := New(10, 10, ModeBWHigh)
	if !r2.Grayscale {
		t.Error("New(..., ModeBWHigh) should set Grayscale=true")
	}
}

func TestClamp(t *testing.T) {
	tests := []struct {
		in, out int
	}{
		{-10, 0},
		{0, 0},
		{128, 128},
		{255, 255},
		{300, 255},
	}
	for _, tt := range tests {
		if got := clamp(tt.in); got != tt.out {
			t.Errorf("clamp(%d) = %d, want %d", tt.in, got, tt.out)
		}
	}
}

func TestRenderer_Render_Color(t *testing.T) {
	r := New(2, 1, ModeColor)
	frame := []byte{
		255, 0, 0, 0, 255, 0,
		0, 0, 255, 255, 255, 255,
	}

	var out bytes.Buffer
	if err := r.Render(&out, frame); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, "\x1b[H") {
		t.Error("Output missing cursor home")
	}
	if !strings.Contains(got, "▀") {
		t.Error("Output missing block character")
	}
	if !strings.Contains(got, "38;2;255;0;0") {
		t.Error("Output missing red foreground")
	}
}

func TestRenderer_Render_Braille(t *testing.T) {
	r := New(1, 1, ModeBraille)

	// Frame: 2x4 pixels.
	// Set top-left (0,0) to white, rest black.
	// This creates contrast.
	// (0,0) is dot 1 (0x1).
	pixelCount := 2 * 4
	frame := make([]byte, pixelCount*3)
	// Set first pixel to white
	frame[0], frame[1], frame[2] = 255, 255, 255

	var out bytes.Buffer
	if err := r.Render(&out, frame); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := out.String()
	// Expect braille dot 1: U+2801
	if !strings.Contains(got, string(rune(0x2801))) {
		t.Errorf("Output missing braille dot 1, got %q", got)
	}
}

func TestRenderer_Render_BWHigh(t *testing.T) {
	r := New(1, 1, ModeBWHigh)
	frame := make([]byte, 2*4)
	frame[0] = 255 // Bright

	var out bytes.Buffer
	if err := r.Render(&out, frame); err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, string(rune(0x2801))) {
		t.Errorf("Output missing braille dot 1, got %q", got)
	}
	if !strings.Contains(got, "\x1b[37m\x1b[40m") {
		t.Error("Output missing BW setup codes")
	}
}

func TestRenderer_Render_ShortFrame(t *testing.T) {
	r := New(2, 1, ModeColor)
	frame := []byte{255, 0, 0}
	var out bytes.Buffer
	if err := r.Render(&out, frame); err != nil {
		t.Errorf("Render failed on short frame: %v", err)
	}
}

type failWriter struct{}

func (f *failWriter) Write(p []byte) (n int, err error) {
	return 0, errors.New("write fail")
}

func TestRender_WriteError(t *testing.T) {
	modes := []Mode{ModeColor, ModeBraille, ModeBWHigh}
	for _, m := range modes {
		r := New(10, 10, m)
		frameSize := 10 * 20 * 3
		if m == ModeBraille || m == ModeBWHigh {
			frameSize = 20 * 40 * 3
			if m == ModeBWHigh {
				frameSize = 20 * 40 // 1 byte per pixel
			}
		}
		frame := make([]byte, frameSize)

		err := r.Render(&failWriter{}, frame)
		if err == nil {
			t.Errorf("Render(%s) expected write error", m)
		}
	}
}

func TestRender_SmallFrame(t *testing.T) {
	// Test with frame smaller than expected to trigger bounds checks
	modes := []Mode{ModeColor, ModeBraille, ModeBWHigh}
	for _, m := range modes {
		r := New(10, 10, m)
		frame := make([]byte, 1) // Very small frame

		var buf bytes.Buffer
		err := r.Render(&buf, frame)
		if err != nil {
			t.Errorf("Render(%s) with small frame failed: %v", m, err)
		}
	}
}
