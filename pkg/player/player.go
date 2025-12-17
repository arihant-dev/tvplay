package player

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"golang.org/x/term"

	"tvplay/pkg/decoder"
	"tvplay/pkg/render"
	"tvplay/pkg/stream"
)

// Dependencies for testing
var (
	termGetSize        = term.GetSize
	streamIsURL        = stream.IsURL
	streamResolve      = stream.Resolve
	decoderStartFFmpeg = decoder.StartFFmpeg
	execCommandContext = exec.CommandContext
	stdout             = io.Writer(os.Stdout)
)

// Play orchestrates the video playback in the terminal.
func Play(ctx context.Context, input string, fps int, modeStr string) error {
	cols, rows, err := termGetSize(int(os.Stdout.Fd()))
	if err != nil {
		// Fallback if not a terminal or error
		cols, rows = 80, 24
	}

	// Resolve URL if needed
	ffInput := input
	if streamIsURL(input) {
		u, err := streamResolve(input)
		if err != nil {
			return fmt.Errorf("resolving stream: %w", err)
		}
		ffInput = u
	}

	// Determine mode
	mode := render.ModeColor
	if modeStr == "braille" {
		mode = render.ModeBraille
	} else if modeStr == "bw-high" {
		mode = render.ModeBWHigh
	}

	// Initialize renderer
	renderer := render.New(cols, rows, mode)

	var pixelW, pixelH int
	if mode == render.ModeBraille || mode == render.ModeBWHigh {
		pixelW = renderer.Cols * 2
		pixelH = renderer.Rows * 4
	} else {
		pixelW = renderer.Cols
		pixelH = renderer.Rows * 2
	}

	// Calculate frame size
	bytesPerPixel := 3
	if renderer.Grayscale {
		bytesPerPixel = 1
	}
	frameSize := pixelW * pixelH * bytesPerPixel

	// Start Audio Player (ffplay)
	audioCmd := execCommandContext(ctx, "ffplay", "-nodisp", "-autoexit", "-hide_banner", "-loglevel", "error", ffInput)
	audioCmd.Stdout = nil
	audioCmd.Stderr = nil

	if err := audioCmd.Start(); err != nil {
		// Audio failure shouldn't stop video
	}

	// Start ffmpeg for Video
	cmd, ffmpegStdout, err := decoderStartFFmpeg(ctx, ffInput, pixelW, pixelH, fps, renderer.Grayscale)
	if err != nil {
		if audioCmd.Process != nil {
			_ = audioCmd.Process.Kill()
		}
		return fmt.Errorf("starting ffmpeg: %w", err)
	}

	// Cleanup
	go func() {
		<-ctx.Done()
		_ = cmd.Process.Kill()
		if audioCmd.Process != nil {
			_ = audioCmd.Process.Kill()
		}
	}()

	// Setup terminal
	fmt.Print("\x1b[2J")   // Clear screen
	fmt.Print("\x1b[?25l") // Hide cursor
	defer func() {
		fmt.Print("\x1b[0m\n")
		fmt.Print("\x1b[?25h") // Show cursor
	}()

	// Loop
	buf := make([]byte, frameSize)
	ticker := time.NewTicker(time.Second / time.Duration(fps))
	defer ticker.Stop()

	for {
		// Read frame
		_, err := io.ReadFull(ffmpegStdout, buf)
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				break
			}
			return err
		}

		// Render
		if err := renderer.Render(stdout, buf); err != nil {
			return err
		}

		// Wait
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}

	// Wait for video to finish
	_ = cmd.Wait()

	// Kill audio if it's still running (video finished first)
	if audioCmd.Process != nil {
		_ = audioCmd.Process.Kill()
	}

	return nil
}
