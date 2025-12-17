package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"tvplay/pkg/player"
)

var (
	playerPlay = player.Play
	osExit     = os.Exit
	logFatalf  = log.Fatalf
)

func main() {
	runFunc()
}

var runFunc = func() {
	// Reset flags for testing
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	var fps int
	var mode string
	flag.IntVar(&fps, "fps", 24, "frames per second to play")
	flag.StringVar(&mode, "mode", "color", "rendering mode: 'bw-high', 'braille', or 'bw-high'")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: %s [options] <video-file-or-url>\n", os.Args[0])
		osExit(2)
		return
	}
	input := flag.Arg(0)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// handle SIGINT/SIGTERM
	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigc
		cancel()
	}()

	if err := playerPlay(ctx, input, fps, mode); err != nil {
		// Don't log error if it's just a context cancel (user interrupt)
		if err != context.Canceled {
			logFatalf("playback failed: %v", err)
		}
	}
}
