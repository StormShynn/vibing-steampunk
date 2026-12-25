package adt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A browser that exits right after it is started must give ErrBrowserStart, not
// a chromedp panic ("close of closed channel") from a second allocation, and the
// persistent profile must be moved aside (kept), then retried once.
func TestCaptureSSOBrowserExitsAtStart(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profile-sap.example.com")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "marker"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// The test binary itself stands in for the browser: it rejects the Chromium
	// flags and exits at once, like a browser that cannot use its profile.
	_, err := CaptureSSOCookies(ctx, SSOOptions{
		TriggerURL:  "https://sap.example.com/sap/bc/adt/",
		BrowserPath: os.Args[0],
		UserDataDir: dir,
		Headless:    true,
		Timeout:     30 * time.Second,
	})
	if !errors.Is(err, ErrBrowserStart) {
		t.Fatalf("want ErrBrowserStart, got %v", err)
	}
	aside, _ := filepath.Glob(dir + ".broken-*")
	if len(aside) != 1 {
		t.Fatalf("profile should be moved aside once, got %v", aside)
	}
	if _, err := os.Stat(filepath.Join(aside[0], "marker")); err != nil {
		t.Fatalf("moved profile should keep its content: %v", err)
	}
}
