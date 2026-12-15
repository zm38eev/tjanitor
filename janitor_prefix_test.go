package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestScanSkipsNonMatchingPrefix(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"tmp-old", "tmp-newer", "cache-old"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
	}
	entries, err := Scan(root, "tmp-")
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("want 2 entries, got %d", len(entries))
	}
	for _, e := range entries {
		if !strings.HasPrefix(filepath.Base(e.Path), "tmp-") {
			t.Fatalf("unexpected entry %s", e.Path)
		}
	}
}

func TestRunHonoursKeep(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "one", 30*time.Hour)
	makeDir(t, root, "two", 20*time.Hour)
	makeDir(t, root, "three", 10*time.Hour)
	report, err := Run(Options{Root: root, TTL: time.Hour, Keep: 1, DryRun: true}, time.Now())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(report.Candidates) != 2 {
		t.Fatalf("want 2 candidates, got %d", len(report.Candidates))
	}
	for _, e := range report.Candidates {
		if filepath.Base(e.Path) == "three" {
			t.Fatal("newest directory should have been kept")
		}
	}
}
