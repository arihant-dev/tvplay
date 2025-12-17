package stream

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestIsURL(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"http://google.com", true},
		{"https://youtube.com", true},
		{"file.mp4", false},
		{"/absolute/path", false},
	}

	for _, tt := range tests {
		if got := IsURL(tt.input); got != tt.want {
			t.Errorf("IsURL(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func fakeExecCommand(command string, args ...string) *exec.Cmd {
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
	// args[0] is the test binary
	// args[1] is -test.run=...
	// args[2] is --
	// args[3] is command (yt-dlp)
	args := os.Args
	for len(args) > 0 {
		if args[0] == "--" {
			args = args[1:]
			break
		}
		args = args[1:]
	}
	if len(args) == 0 {
		os.Exit(2)
	}

	cmd := args[0]
	if cmd == "yt-dlp" {
		// Check the URL argument
		target := args[len(args)-1]
		if target == "https://good.com" {
			fmt.Println("https://direct.link/video.mp4")
			os.Exit(0)
		} else if target == "https://empty.com" {
			// Print nothing
			os.Exit(0)
		} else {
			os.Exit(1)
		}
	}
	os.Exit(1)
}

func TestResolve(t *testing.T) {
	execCommand = fakeExecCommand
	defer func() { execCommand = exec.Command }()

	// Case 1: Success
	u, err := Resolve("https://good.com")
	if err != nil {
		t.Errorf("Resolve(good) failed: %v", err)
	}
	if u != "https://direct.link/video.mp4" {
		t.Errorf("Resolve(good) = %q, want direct link", u)
	}

	// Case 2: Error (exit code 1)
	_, err = Resolve("https://bad.com")
	if err == nil {
		t.Error("Resolve(bad) should fail")
	}

	// Case 3: Empty output
	_, err = Resolve("https://empty.com")
	if err == nil {
		t.Error("Resolve(empty) should fail with 'no URL'")
	} else if err.Error() != "yt-dlp returned no URL" {
		t.Errorf("Resolve(empty) error = %v, want 'yt-dlp returned no URL'", err)
	}
}
