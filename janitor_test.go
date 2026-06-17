package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func makeDir(t *testing.T, root, name string, age time.Duration) string {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
	stamp := time.Now().Add(-age)
	if err := os.Chtimes(p, stamp, stamp); err != nil {
		t.Fatalf("chtimes %s: %v", p, err)
	}
	return p
}

func TestDryRunKeepsDirectories(t *testing.T) {
	root := t.TempDir()
	stale := makeDir(t, root, "tmp-stale", 48*time.Hour)
	makeDir(t, root, "tmp-fresh", time.Hour)
	report, err := Run(Options{Root: root, TTL: 24 * time.Hour, DryRun: true}, time.Now())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(report.Candidates) != 1 {
		t.Fatalf("want 1 candidate, got %d", len(report.Candidates))
	}
	if report.Candidates[0].Path != stale {
		t.Fatalf("unexpected candidate %s", report.Candidates[0].Path)
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatalf("dry run removed %s: %v", stale, err)
	}
}

func TestRunRemovesStale(t *testing.T) {
	root := t.TempDir()
	stale := makeDir(t, root, "build-old", 72*time.Hour)
	fresh := makeDir(t, root, "build-fresh", time.Minute)
	report, err := Run(Options{Root: root, TTL: 24 * time.Hour, DryRun: false}, time.Now())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(report.Removed) != 1 {
		t.Fatalf("want 1 removal, got %d", len(report.Removed))
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale directory still present: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Fatalf("fresh directory was touched: %v", err)
	}
}

func TestKeepNewest(t *testing.T) {
	root := t.TempDir()
	makeDir(t, root, "a", 10*time.Hour)
	makeDir(t, root, "b", 20*time.Hour)
	makeDir(t, root, "c", 30*time.Hour)
	report, err := Run(Options{Root: root, TTL: time.Hour, Keep: 1, DryRun: true}, time.Now())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(report.Candidates) != 2 {
		t.Fatalf("want 2 candidates, got %d", len(report.Candidates))
	}
	if filepath.Base(report.Candidates[1].Path) != "b" {
		t.Fatalf("newest directory should be kept, got %s", report.Candidates[1].Path)
	}
}

func TestInvalidTTL(t *testing.T) {
	if _, err := Run(Options{Root: t.TempDir(), TTL: 0}, time.Now()); err == nil {
		t.Fatal("want an error for a zero ttl")
	}
}

func TestGuardRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	if err := guard(root, filepath.Join(root, "..", "escape")); err == nil {
		t.Fatal("want an error for a sibling path")
	}
	if err := guard(root, root); err == nil {
		t.Fatal("want an error for the root itself")
	}
	if err := guard(root, filepath.Join(root, "child")); err != nil {
		t.Fatalf("child path should be allowed: %v", err)
	}
}
