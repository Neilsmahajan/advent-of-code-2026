package aoc

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// userAgent follows the Advent of Code request to identify automated tools.
const userAgent = "github.com/neilsmahajan/advent-of-code-2026 (input fetcher)"

// ErrNoSession means no session cookie is configured.
var ErrNoSession = errors.New("no session cookie: set AOC_SESSION or write it to ~/.config/aoc/session")

// Session returns the adventofcode.com session cookie from AOC_SESSION or
// ~/.config/aoc/session.
func Session() (string, error) {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", ErrNoSession
	}
	b, err := os.ReadFile(filepath.Join(home, ".config", "aoc", "session"))
	if err != nil {
		return "", ErrNoSession
	}
	if s := strings.TrimSpace(string(b)); s != "" {
		return s, nil
	}
	return "", ErrNoSession
}

// FetchInput downloads a day's input to dest, unless dest already exists.
// Inputs are personal to your account, so they are git-ignored.
func FetchInput(day int, dest string) error {
	if _, err := os.Stat(dest); err == nil {
		return nil
	}
	session, err := Session()
	if err != nil {
		return err
	}

	url := fmt.Sprintf("https://adventofcode.com/%d/day/%d/input", Year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.AddCookie(&http.Cookie{Name: "session", Value: session})

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		hint := ""
		switch {
		case resp.StatusCode == http.StatusNotFound:
			hint = " (puzzle not unlocked yet?)"
		case resp.StatusCode >= 400:
			hint = " (session cookie expired or wrong? copy a fresh one from the browser)"
		}
		if i := strings.IndexByte(msg, '\n'); i >= 0 {
			msg = msg[:i]
		}
		return fmt.Errorf("GET %s: %s%s: %s", url, resp.Status, hint, msg)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, body, 0o644)
}
