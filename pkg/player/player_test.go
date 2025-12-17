package player

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"testing"
	"time"
)

func TestPlay_Success(t *testing.T) {
	// Save originals
	origGetSize := termGetSize
	origIsURL := streamIsURL
	origResolve := streamResolve
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout

	defer func() {
		termGetSize = origGetSize
		streamIsURL = origIsURL
		streamResolve = origResolve
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	// Mocks
	termGetSize = func(fd int) (int, int, error) {
		return 10, 10, nil
	}
	streamIsURL = func(s string) bool {
		return s == "http://test.com"
	}
	streamResolve = func(s string) (string, error) {
		return "resolved_url", nil
	}
	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		cmd := exec.Command("true")
		cmd.Start()

		pr, pw := io.Pipe()
		go func() {
			// 10x10 term -> 10x20 pixels -> 600 bytes
			frameSize := 10 * 20 * 3
			pw.Write(make([]byte, frameSize))
			pw.Close()
		}()
		return cmd, pr, nil
	}
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	var outBuf bytes.Buffer
	stdout = &outBuf

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	err := Play(ctx, "http://test.com", 24, "color")
	if err != nil {
		t.Errorf("Play failed: %v", err)
	}
	if outBuf.Len() == 0 {
		t.Error("No output written")
	}
}

func TestPlay_ResolveError(t *testing.T) {
	// Save originals
	origIsURL := streamIsURL
	origResolve := streamResolve
	origGetSize := termGetSize
	defer func() {
		streamIsURL = origIsURL
		streamResolve = origResolve
		termGetSize = origGetSize
	}()

	termGetSize = func(fd int) (int, int, error) { return 80, 24, nil }
	streamIsURL = func(s string) bool { return true }
	streamResolve = func(s string) (string, error) { return "", errors.New("resolve fail") }

	err := Play(context.Background(), "http://bad.com", 24, "color")
	if err == nil {
		t.Error("Expected error")
	}
}

func TestPlay_FFmpegError(t *testing.T) {
	// Save originals
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origGetSize := termGetSize
	origIsURL := streamIsURL
	defer func() {
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		termGetSize = origGetSize
		streamIsURL = origIsURL
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	streamIsURL = func(s string) bool { return false }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		return nil, nil, errors.New("ffmpeg fail")
	}

	err := Play(context.Background(), "file.mp4", 24, "color")
	if err == nil {
		t.Error("Expected error")
	}
}

func TestPlay_Modes(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = io.Discard

	modes := []string{"braille", "bw-high"}
	for _, m := range modes {
		decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
			cmd := exec.Command("true")
			cmd.Start()
			pr, pw := io.Pipe()
			go func() {
				// Calculate size based on mode
				// Braille/BWHigh: 10x10 term -> 20x40 pixels
				// BWHigh: 1 byte/pixel, Braille: 3 bytes/pixel
				size := 20 * 40
				if m == "braille" {
					size *= 3
				}
				pw.Write(make([]byte, size))
				pw.Close()
			}()
			return cmd, pr, nil
		}

		err := Play(context.Background(), "file", 24, m)
		if err != nil {
			t.Errorf("Play(%s) failed: %v", m, err)
		}
	}
}

func TestPlay_TermError(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	// Return error, should fallback to 80x24
	termGetSize = func(fd int) (int, int, error) { return 0, 0, errors.New("fail") }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = io.Discard

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		if w != 80 || h != 48 { // 24*2
			t.Errorf("Expected fallback size 80x48, got %dx%d", w, h)
		}
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		pw.Close()
		return cmd, pr, nil
	}

	Play(context.Background(), "file", 24, "color")
}

func TestPlay_ReadError(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = io.Discard

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		// Write partial frame then close
		go func() {
			pw.Write([]byte{1, 2, 3})
			pw.CloseWithError(errors.New("read fail"))
		}()
		return cmd, pr, nil
	}

	err := Play(context.Background(), "file", 24, "color")
	if err == nil {
		t.Error("Expected error on partial read")
	}
}

func TestPlay_URL(t *testing.T) {
	origIsURL := streamIsURL
	origResolve := streamResolve
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		streamIsURL = origIsURL
		streamResolve = origResolve
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	streamIsURL = func(s string) bool { return true }
	streamResolve = func(s string) (string, error) { return "resolved_url", nil }

	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = io.Discard

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		if input != "resolved_url" {
			t.Errorf("Expected input 'resolved_url', got '%s'", input)
		}
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		pw.Close()
		return cmd, pr, nil
	}

	Play(context.Background(), "http://example.com", 24, "color")
}

func TestPlay_AudioStartError(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	// Return a command that will fail to start
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("non_existent_executable_for_test")
	}
	stdout = io.Discard

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		pw.Close()
		return cmd, pr, nil
	}

	// Should not return error, just log/ignore audio failure
	err := Play(context.Background(), "file", 24, "color")
	if err != nil {
		t.Errorf("Play failed despite audio start error: %v", err)
	}
}

type failWriter struct{}

func (f *failWriter) Write(p []byte) (n int, err error) {
	return 0, errors.New("write fail")
}

func TestPlay_RenderError(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = &failWriter{}

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		go func() {
			pw.Write(make([]byte, 10*20*3)) // Write one frame
			pw.Close()
		}()
		return cmd, pr, nil
	}

	err := Play(context.Background(), "file", 24, "color")
	if err == nil {
		t.Error("Expected render error")
	}
}

func TestPlay_ContextCancel(t *testing.T) {
	origGetSize := termGetSize
	origStartFFmpeg := decoderStartFFmpeg
	origExec := execCommandContext
	origStdout := stdout
	defer func() {
		termGetSize = origGetSize
		decoderStartFFmpeg = origStartFFmpeg
		execCommandContext = origExec
		stdout = origStdout
	}()

	termGetSize = func(fd int) (int, int, error) { return 10, 10, nil }
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}
	stdout = io.Discard

	ctx, cancel := context.WithCancel(context.Background())

	decoderStartFFmpeg = func(ctx context.Context, input string, w, h, fps int, gray bool) (*exec.Cmd, io.ReadCloser, error) {
		cmd := exec.Command("true")
		cmd.Start()
		pr, pw := io.Pipe()
		go func() {
			// Write frames forever until context cancel
			for {
				select {
				case <-ctx.Done():
					pw.Close()
					return
				default:
					pw.Write(make([]byte, 10*20*3))
					time.Sleep(10 * time.Millisecond)
				}
			}
		}()
		return cmd, pr, nil
	}

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	err := Play(ctx, "file", 24, "color")
	if err != context.Canceled {
		t.Errorf("Expected context canceled error, got %v", err)
	}
}
