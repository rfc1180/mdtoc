package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSlugifyGitHubRules(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Hello World", "hello-world"},
		{"Foo - Bar", "foo---bar"},
		{"C++ & Go: 100% Fast!", "c--go-100-fast"},
		{"snake_case_name", "snake_case_name"},
		{"__init__", "__init__"},
		{"Привет, мир!", "привет-мир"},
		{"日本語の見出し 123", "日本語の見出し-123"},
		{"Café & Résumé", "café--résumé"},
		{"🚀 Quick Start", "-quick-start"},
		{"v0.1.0 (Beta)", "v010-beta"},
	}

	for _, tc := range tests {
		got := Slugify(tc.in)
		if got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseHeadingsDuplicatesAndInlineMarkdown(t *testing.T) {
	md := strings.Join([]string{
		"# Usage",
		"",
		"## Usage",
		"",
		"### Usage",
		"",
		"## Usage 1",
		"",
		"## [API **Docs**](https://example.com) & `__init__`",
		"",
		"## Closing Hashes ###",
		"",
		"## _Emphasized_ `a * b` <span>HTML</span>",
	}, "\n")

	headings := ParseHeadings(md)
	want := []struct {
		level int
		text  string
		slug  string
	}{
		{1, "Usage", "usage"},
		{2, "Usage", "usage-1"},
		{3, "Usage", "usage-2"},
		{2, "Usage 1", "usage-1-1"},
		{2, "API Docs & __init__", "api-docs--__init__"},
		{2, "Closing Hashes", "closing-hashes"},
		{2, "Emphasized a * b HTML", "emphasized-a--b-html"},
	}

	if len(headings) != len(want) {
		t.Fatalf("got %d headings, want %d: %+v", len(headings), len(want), headings)
	}
	for i, w := range want {
		h := headings[i]
		if h.Level != w.level || h.Text != w.text || h.Slug != w.slug {
			t.Errorf("heading[%d] = {%d %q %q}, want {%d %q %q}",
				i, h.Level, h.Text, h.Slug, w.level, w.text, w.slug)
		}
	}
}

func TestParseHeadingsSkipsFencedCodeAndFrontmatter(t *testing.T) {
	md := strings.Join([]string{
		"---",
		"title: Example",
		"# Not a heading",
		"---",
		"",
		"# Real Title",
		"",
		"```markdown",
		"# Fake Heading in Backticks",
		"## Another Fake",
		"```",
		"",
		"~~~bash",
		"# Shell comment",
		"~~~",
		"",
		"````markdown",
		"```",
		"## Nested Fence Fake",
		"```",
		"````",
		"",
		"## Real Section",
	}, "\n")

	headings := ParseHeadings(md)
	if len(headings) != 2 {
		t.Fatalf("got %d headings, want 2: %+v", len(headings), headings)
	}
	if headings[0].Text != "Real Title" || headings[1].Text != "Real Section" {
		t.Errorf("unexpected headings: %+v", headings)
	}
}

func TestRenderTOCOptions(t *testing.T) {
	md := "# Title\n## Install\n### Homebrew\n#### Flags\n##### Deep\n## Usage\n"
	headings := ParseHeadings(md)

	t.Run("default", func(t *testing.T) {
		got := RenderTOC(headings, DefaultOptions())
		want := strings.Join([]string{
			"- [Install](#install)",
			"  - [Homebrew](#homebrew)",
			"    - [Flags](#flags)",
			"- [Usage](#usage)",
		}, "\n")
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("star bullet and depth", func(t *testing.T) {
		opts := Options{MinDepth: 2, MaxDepth: 3, Bullet: "*"}
		got := RenderTOC(headings, opts)
		want := strings.Join([]string{
			"* [Install](#install)",
			"  * [Homebrew](#homebrew)",
			"* [Usage](#usage)",
		}, "\n")
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("ordered", func(t *testing.T) {
		opts := Options{MinDepth: 1, MaxDepth: 2, Bullet: "-", Ordered: true}
		got := RenderTOC(headings, opts)
		want := strings.Join([]string{
			"1. [Title](#title)",
			"  1. [Install](#install)",
			"  1. [Usage](#usage)",
		}, "\n")
		if got != want {
			t.Errorf("got:\n%s\nwant:\n%s", got, want)
		}
	})
}

func TestUpdateMarkersIgnoresCodeBlocks(t *testing.T) {
	doc := strings.Join([]string{
		"# Demo",
		"",
		"```markdown",
		"<!-- toc -->",
		"<!-- /toc -->",
		"```",
		"",
		"<!-- toc -->",
		"- [Old](#old)",
		"<!-- /toc -->",
		"",
		"## New Section",
		"",
	}, "\n")

	toc := RenderTOC(ParseHeadings(doc), DefaultOptions())
	updated, found, err := UpdateMarkers(doc, toc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found {
		t.Fatal("expected markers to be found")
	}
	if !strings.Contains(updated, "```markdown\n<!-- toc -->\n<!-- /toc -->\n```") {
		t.Errorf("code block markers were modified:\n%s", updated)
	}
	if !strings.Contains(updated, "<!-- toc -->\n\n- [New Section](#new-section)\n\n<!-- /toc -->") {
		t.Errorf("real markers not updated properly:\n%s", updated)
	}
}

func TestUpdateMarkersUnclosedError(t *testing.T) {
	doc := "# Title\n<!-- toc -->\n## Section\n"
	_, _, err := UpdateMarkers(doc, "- [Section](#section)")
	if err == nil {
		t.Fatal("expected error for unclosed <!-- toc --> marker")
	}
}

func TestCLIWriteAndCheck(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "README.md")
	initial := strings.Join([]string{
		"# Project",
		"",
		"<!-- toc -->",
		"- [Stale](#stale)",
		"<!-- /toc -->",
		"",
		"## Install",
		"",
		"## Usage",
		"",
	}, "\n")

	if err := os.WriteFile(path, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	// --check should fail (exit 1) on stale TOC
	code := run([]string{"--check", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("--check on stale file: got exit %d, want 1 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "out of date") {
		t.Errorf("expected 'out of date' in stderr, got %q", stderr.String())
	}

	// -w should update in place and exit 0
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-w", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("-w failed: exit %d, stderr: %s", code, stderr.String())
	}

	// --check should now pass (exit 0)
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"--check", path}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("--check after -w: got exit %d, want 0 (stderr: %s)", code, stderr.String())
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "- [Install](#install)\n- [Usage](#usage)") {
		t.Errorf("unexpected file content after -w:\n%s", string(data))
	}
}

func TestCLIStdinAndFlags(t *testing.T) {
	input := "# Top\n## Alpha\n### Beta\n"

	var stdout, stderr bytes.Buffer
	code := run([]string{"--bullet", "*"}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("stdin mode failed: exit %d, stderr: %s", code, stderr.String())
	}
	want := "* [Alpha](#alpha)\n  * [Beta](#beta)\n"
	if stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}

	// Version flag
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"--version"}, strings.NewReader(""), &stdout, &stderr)
	if code != 0 || !strings.HasPrefix(stdout.String(), "mdtoc ") {
		t.Errorf("--version: exit %d, stdout %q", code, stdout.String())
	}

	// Invalid flag combination
	stdout.Reset()
	stderr.Reset()
	code = run([]string{"-w", "--check", "README.md"}, strings.NewReader(""), &stdout, &stderr)
	if code != 2 {
		t.Errorf("-w --check: got exit %d, want 2", code)
	}
}
