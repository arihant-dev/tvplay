package decoder

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

var execCommandContext = exec.CommandContext

// StartFFmpeg starts an ffmpeg process to stream raw video.
// If grayscale is true, it outputs gray8 (1 byte per pixel).
// Otherwise, it outputs rgb24 (3 bytes per pixel).
func StartFFmpeg(ctx context.Context, input string, width, height, fps int, grayscale bool) (*exec.Cmd, io.ReadCloser, error) {
	pixFmt := "rgb24"
	if grayscale {
		pixFmt = "gray"
	}

	args := []string{
		"-i", input,
		"-vf", fmt.Sprintf("scale=%d:%d:flags=lanczos", width, height),
		"-r", fmt.Sprintf("%d", fps),
		"-f", "rawvideo",
		"-pix_fmt", pixFmt,
		"-",
	}
	cmd := execCommandContext(ctx, "ffmpeg", args...)
	cmd.Stderr = os.Stderr // Keep stderr for debugging/errors
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	return cmd, stdout, nil
}
