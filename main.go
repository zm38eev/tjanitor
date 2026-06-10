package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tjanitor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	ttl := fs.Duration("ttl", 24*time.Hour, "minimum age before a directory counts as stale")
	dryRun := fs.Bool("dry-run", true, "report candidates without deleting them")
	prefix := fs.String("prefix", "", "only consider directories whose name starts with this prefix")
	keep := fs.Int("keep", 0, "always keep the N newest matching directories")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: tjanitor <dir> [--ttl 24h] [--dry-run=false] [--prefix tmp-] [--keep 2]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	report, err := Run(Options{
		Root:   fs.Arg(0),
		TTL:    *ttl,
		Prefix: *prefix,
		Keep:   *keep,
		DryRun: *dryRun,
	}, time.Now())
	if err != nil {
		fmt.Fprintln(stderr, "tjanitor:", err)
		return 1
	}
	PrintReport(stdout, report)
	return 0
}
