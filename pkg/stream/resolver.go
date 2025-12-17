package stream

import (
	"bufio"
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// execCommand is a variable to allow mocking in tests.
var execCommand = exec.Command

// IsURL checks if the input string looks like a URL.
func IsURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// Resolve uses yt-dlp to get a direct media URL for the given remote page.
func Resolve(pageURL string) (string, error) {
	// use yt-dlp -f best -g to get direct media URL
	cmd := execCommand("yt-dlp", "-f", "best", "-g", pageURL)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	if sc.Scan() {
		u := strings.TrimSpace(sc.Text())
		if u != "" {
			return u, nil
		}
	}
	return "", errors.New("yt-dlp returned no URL")
}
