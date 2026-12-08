package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var version = "dev"

const usageText = `mdtoc — generate and CI-check GitHub-compatible Markdown tables of contents

Usage:
  mdtoc [flags] [file ...]
  cat README.md | mdtoc [flags]

Modes:
  (default)   Print generated Markdown TOC to stdout
  -w          Update TOC in-place between <!-- toc --> and <!-- /toc -->
  --check     Verify TOC markers are up-to-date (exit 0 clean, 1 stale)

Flags:
  --min-depth int    Minimum heading level to include (1-6, default 2)
  --max-depth int    Maximum heading level to include (1-6, default 4)
  --bullet string    List bullet character: - or * (default "-")
  --ordered          Use ordered list markers (1.) instead of bullets
  --version          Print version and exit
  --help             Show this help message
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts := DefaultOptions()
	var writeMode, checkMode, showVersion, showHelp bool

	fs := flag.NewFlagSet("mdtoc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usageText) }

	fs.BoolVar(&writeMode, "w", false, "update TOC in-place")
	fs.BoolVar(&writeMode, "write", false, "update TOC in-place")
	fs.BoolVar(&checkMode, "check", false, "verify TOC markers are up-to-date")
	fs.IntVar(&opts.MinDepth, "min-depth", opts.MinDepth, "minimum heading depth")
	fs.IntVar(&opts.MaxDepth, "max-depth", opts.MaxDepth, "maximum heading depth")
	fs.StringVar(&opts.Bullet, "bullet", opts.Bullet, "bullet character (- or *)")
	fs.BoolVar(&opts.Ordered, "ordered", false, "use ordered list markers")
	fs.BoolVar(&showVersion, "version", false, "print version")
	fs.BoolVar(&showHelp, "help", false, "show help")
	fs.BoolVar(&showHelp, "h", false, "show help")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if showHelp {
		fmt.Fprint(stdout, usageText)
		return 0
	}
	if showVersion {
		fmt.Fprintf(stdout, "mdtoc %s\n", version)
		return 0
	}
	if err := validateOptions(opts, writeMode, checkMode); err != nil {
		fmt.Fprintf(stderr, "mdtoc: %v\n", err)
		return 2
	}

	files := fs.Args()
	if len(files) == 0 {
		if writeMode || checkMode {
			fmt.Fprintln(stderr, "mdtoc: -w and --check require at least one file")
			return 2
		}
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "mdtoc: read stdin: %v\n", err)
			return 1
		}
		if toc := RenderTOC(ParseHeadings(string(data)), opts); toc != "" {
			fmt.Fprintln(stdout, toc)
		}
		return 0
	}

	if writeMode || checkMode {
		return processMarkerFiles(files, writeMode, stderr, opts)
	}
	return runPrint(files, stdout, stderr, opts)
}

func validateOptions(opts Options, writeMode, checkMode bool) error {
	switch {
	case writeMode && checkMode:
		return fmt.Errorf("cannot combine -w and --check")
	case opts.MinDepth < 1 || opts.MinDepth > 6 || opts.MaxDepth < 1 || opts.MaxDepth > 6:
		return fmt.Errorf("--min-depth and --max-depth must be between 1 and 6")
	case opts.MinDepth > opts.MaxDepth:
		return fmt.Errorf("--min-depth (%d) cannot exceed --max-depth (%d)", opts.MinDepth, opts.MaxDepth)
	case opts.Bullet != "-" && opts.Bullet != "*":
		return fmt.Errorf("--bullet must be '-' or '*'")
	default:
		return nil
	}
}

func runPrint(files []string, stdout, stderr io.Writer, opts Options) int {
	exitCode := 0
	for i, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(stderr, "mdtoc: %v\n", err)
			exitCode = 1
			continue
		}
		toc := RenderTOC(ParseHeadings(string(data)), opts)
		if len(files) > 1 {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			fmt.Fprintf(stdout, "<!-- %s -->\n", path)
		}
		if toc != "" {
			fmt.Fprintln(stdout, toc)
		}
	}
	return exitCode
}

func processMarkerFiles(files []string, writeMode bool, stderr io.Writer, opts Options) int {
	exitCode := 0
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			fmt.Fprintf(stderr, "mdtoc: %v\n", err)
			exitCode = 1
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(stderr, "mdtoc: %v\n", err)
			exitCode = 1
			continue
		}
		orig := string(data)
		toc := RenderTOC(ParseHeadings(orig), opts)
		updated, found, err := UpdateMarkers(orig, toc)
		if err != nil {
			fmt.Fprintf(stderr, "mdtoc: %s: %v\n", path, err)
			exitCode = 1
			continue
		}
		if !found {
			fmt.Fprintf(stderr, "mdtoc: %s: no <!-- toc --> marker found\n", path)
			exitCode = 1
			continue
		}
		if updated == orig {
			continue
		}
		if !writeMode {
			fmt.Fprintf(stderr, "mdtoc: %s: TOC is out of date\n", path)
			exitCode = 1
			continue
		}
		if err := os.WriteFile(path, []byte(updated), info.Mode().Perm()); err != nil {
			fmt.Fprintf(stderr, "mdtoc: %v\n", err)
			exitCode = 1
		}
	}
	return exitCode
}
