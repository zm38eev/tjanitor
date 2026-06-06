package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Options controls a single janitor run.
type Options struct {
	Root   string
	TTL    time.Duration
	Prefix string
	Keep   int
	DryRun bool
}

// Entry is a directory the scanner found under the root.
type Entry struct {
	Path    string
	ModTime time.Time
	Size    int64
}

// Failure records a candidate that could not be removed.
type Failure struct {
	Path string
	Err  error
}

// Report is the outcome of a run, whether or not anything was deleted.
type Report struct {
	Root       string
	DryRun     bool
	Scanned    int
	Candidates []Entry
	Removed    []Entry
	Failed     []Failure
}

// Run scans the root and removes stale directories unless dry-run is set.
func Run(opts Options, now time.Time) (Report, error) {
	if opts.TTL <= 0 {
		return Report{}, fmt.Errorf("ttl must be positive, got %s", opts.TTL)
	}
	if opts.Keep < 0 {
		return Report{}, fmt.Errorf("keep must be zero or positive, got %d", opts.Keep)
	}
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return Report{}, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return Report{}, err
	}
	if !info.IsDir() {
		return Report{}, fmt.Errorf("%s is not a directory", root)
	}
	if isDangerousRoot(root) {
		return Report{}, fmt.Errorf("refusing to clean %s", root)
	}
	entries, err := Scan(root, opts.Prefix)
	if err != nil {
		return Report{}, err
	}
	report := Report{Root: root, DryRun: opts.DryRun, Scanned: len(entries)}
	for _, e := range entries {
		if now.Sub(e.ModTime) < opts.TTL {
			continue
		}
		report.Candidates = append(report.Candidates, e)
	}
	if opts.Keep > 0 && len(report.Candidates) > opts.Keep {
		report.Candidates = report.Candidates[:len(report.Candidates)-opts.Keep]
	}
	if opts.DryRun {
		return report, nil
	}
	for _, e := range report.Candidates {
		if err := guard(root, e.Path); err != nil {
			report.Failed = append(report.Failed, Failure{Path: e.Path, Err: err})
			continue
		}
		if err := os.RemoveAll(e.Path); err != nil {
			report.Failed = append(report.Failed, Failure{Path: e.Path, Err: err})
			continue
		}
		report.Removed = append(report.Removed, e)
	}
	return report, nil
}

// Scan lists direct child directories of root, oldest first.
func Scan(root, prefix string) ([]Entry, error) {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(dirs))
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		if prefix != "" && !strings.HasPrefix(d.Name(), prefix) {
			continue
		}
		info, err := d.Info()
		if err != nil {
			continue
		}
		p := filepath.Join(root, d.Name())
		entries = append(entries, Entry{Path: p, ModTime: info.ModTime(), Size: dirSize(p)})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].ModTime.Before(entries[j].ModTime)
	})
	return entries, nil
}

func guard(root, path string) error {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return fmt.Errorf("path outside root: %w", err)
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path escapes root: %s", path)
	}
	return nil
}

func isDangerousRoot(root string) bool {
	clean := filepath.Clean(root)
	if clean == string(filepath.Separator) {
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && clean == filepath.Clean(home) {
		return true
	}
	return false
}

func dirSize(root string) int64 {
	var total int64
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil
		}
		if d.Type().IsRegular() {
			if info, statErr := d.Info(); statErr == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// PrintReport writes a human readable summary of a run.
func PrintReport(w io.Writer, r Report) {
	mode := "apply"
	if r.DryRun {
		mode = "dry-run"
	}
	fmt.Fprintf(w, "root: %s\nmode: %s\nscanned: %d\n", r.Root, mode, r.Scanned)
	for _, e := range r.Candidates {
		verb := "would remove"
		if !r.DryRun {
			verb = "remove"
		}
		fmt.Fprintf(w, "%s %s (age %s, %s)\n", verb, e.Path, formatAge(time.Since(e.ModTime)), formatSize(e.Size))
	}
	if r.DryRun {
		fmt.Fprintf(w, "%d stale directories, nothing removed\n", len(r.Candidates))
		return
	}
	fmt.Fprintf(w, "%d stale directories, %d removed, %d failed\n", len(r.Candidates), len(r.Removed), len(r.Failed))
	for _, f := range r.Failed {
		fmt.Fprintf(w, "failed %s: %v\n", f.Path, f.Err)
	}
}

func formatAge(d time.Duration) string {
	if d < time.Hour {
		return d.Round(time.Minute).String()
	}
	return d.Round(time.Hour).String()
}

func formatSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB"}
	value := float64(n) / 1024
	for _, unit := range units {
		if value < 1024 {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
		value /= 1024
	}
	return fmt.Sprintf("%.1f PiB", value)
}
