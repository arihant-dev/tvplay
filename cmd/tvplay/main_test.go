package main

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestRun_Success(t *testing.T) {
	origArgs := os.Args
	origPlay := playerPlay
	origExit := osExit
	defer func() {
		os.Args = origArgs
		playerPlay = origPlay
		osExit = origExit
	}()

	os.Args = []string{"tvplay", "video.mp4"}

	called := false
	playerPlay = func(ctx context.Context, input string, fps int, mode string) error {
		called = true
		if input != "video.mp4" {
			t.Errorf("Expected input 'video.mp4', got '%s'", input)
		}
		return nil
	}

	runFunc()

	if !called {
		t.Error("playerPlay was not called")
	}
}

func TestRun_NoArgs(t *testing.T) {
	origArgs := os.Args
	origExit := osExit
	defer func() {
		os.Args = origArgs
		osExit = origExit
	}()

	os.Args = []string{"tvplay"}

	exitCode := 0
	osExit = func(code int) {
		exitCode = code
	}

	runFunc()

	if exitCode != 2 {
		t.Errorf("Expected exit code 2, got %d", exitCode)
	}
}

func TestRun_PlayError(t *testing.T) {
	origArgs := os.Args
	origPlay := playerPlay
	origFatal := logFatalf
	defer func() {
		os.Args = origArgs
		playerPlay = origPlay
		logFatalf = origFatal
	}()

	os.Args = []string{"tvplay", "video.mp4"}

	playerPlay = func(ctx context.Context, input string, fps int, mode string) error {
		return errors.New("play error")
	}

	fatalCalled := false
	logFatalf = func(format string, v ...interface{}) {
		fatalCalled = true
	}

	runFunc()

	if !fatalCalled {
		t.Error("logFatalf was not called on error")
	}
}

func TestRun_CancelError(t *testing.T) {
	origArgs := os.Args
	origPlay := playerPlay
	origFatal := logFatalf
	defer func() {
		os.Args = origArgs
		playerPlay = origPlay
		logFatalf = origFatal
	}()

	os.Args = []string{"tvplay", "video.mp4"}

	playerPlay = func(ctx context.Context, input string, fps int, mode string) error {
		return context.Canceled
	}

	fatalCalled := false
	logFatalf = func(format string, v ...interface{}) {
		fatalCalled = true
	}

	runFunc()

	if fatalCalled {
		t.Error("logFatalf should not be called on context canceled")
	}
}

func TestMainFunc(t *testing.T) {
	origRun := runFunc
	defer func() { runFunc = origRun }()

	called := false
	runFunc = func() {
		called = true
	}

	main()

	if !called {
		t.Error("main() did not call runFunc")
	}
}
