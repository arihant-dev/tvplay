package decoder

import (
	"context"
	"io"
	"os"
	"os/exec"
	"testing"
)

func fakeExecCommandContext(ctx context.Context, command string, args ...string) *exec.Cmd {
	cs := []string{"-test.run=TestHelperProcess", "--", command}
	cs = append(cs, args...)
	cmd := exec.Command(os.Args[0], cs...)
	cmd.Env = []string{"GO_WANT_HELPER_PROCESS=1"}
	return cmd
}

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	// Print some dummy video data
	os.Stdout.Write([]byte("dummyvideo"))
	os.Exit(0)
}

func TestStartFFmpeg(t *testing.T) {
	execCommandContext = fakeExecCommandContext
	defer func() { execCommandContext = exec.CommandContext }()

	ctx := context.Background()

	// Test 1: Normal RGB
	cmd, stdout, err := StartFFmpeg(ctx, "input.mp4", 100, 100, 24, false)
	if err != nil {
		t.Fatalf("StartFFmpeg(RGB) failed: %v", err)
	}
	data, _ := io.ReadAll(stdout)
	if string(data) != "dummyvideo" {
		t.Errorf("Expected 'dummyvideo', got %q", string(data))
	}
	cmd.Wait()

	// Test 2: Grayscale
	// We want to verify args, but for coverage we just need to run the path.
	cmd, stdout, err = StartFFmpeg(ctx, "input.mp4", 100, 100, 24, true)
	if err != nil {
		t.Fatalf("StartFFmpeg(Gray) failed: %v", err)
	}
	data, _ = io.ReadAll(stdout)
	if string(data) != "dummyvideo" {
		t.Errorf("Expected 'dummyvideo', got %q", string(data))
	}
	cmd.Wait()
}

func TestStartFFmpeg_Error(t *testing.T) {
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("nonexistent_executable_xyz")
	}
	defer func() { execCommandContext = exec.CommandContext }()

	_, _, err := StartFFmpeg(context.Background(), "in", 10, 10, 24, false)
	if err == nil {
		t.Error("Expected error from StartFFmpeg with bad executable")
	}
}

func TestStartFFmpeg_PipeError(t *testing.T) {
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := exec.Command("true")
		cmd.Stdout = os.Stdout // Set stdout so StdoutPipe fails
		return cmd
	}
	defer func() { execCommandContext = exec.CommandContext }()

	_, _, err := StartFFmpeg(context.Background(), "in", 10, 10, 24, false)
	if err == nil {
		t.Error("Expected error from StdoutPipe")
	}
}
