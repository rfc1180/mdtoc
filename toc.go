package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Options controls Table of Contents generation.
type Options struct {
	MinDepth int
	MaxDepth int
	Bullet   string
	Ordered  bool
}

// DefaultOptions returns standard TOC generation defaults.
func DefaultOptions() Options {
	return Options{MinDepth: 2, MaxDepth: 4, Bullet: "-"}
}

// Heading represents a parsed Markdown ATX heading with its GitHub anchor slug.
type Heading struct {
	Level int
	Text  string
	Slug  string
	Line  int
}

var (
	reHTMLTag  = regexp.MustCompile(`<[^>]+>`)
	reImgLink  = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	reRefLink  = regexp.MustCompile(`!?\[([^\]]*)\]\[[^\]]*\]`)
	reCodeSpan = regexp.MustCompile("`+([^`]+)`+")
)

type fenceTracker struct {
	ch byte
	n  int
}

// step updates fence state for line and reports whether line is inside or part of a fence.
func (f *fenceTracker) step(line string) bool {
	rest, ok := trimUpTo3Spaces(line)
	if f.n > 0 {
		if ok && len(rest) >= f.n && rest[0] == f.ch {
			k := countPrefix(rest, f.ch)
			if k >= f.n && strings.Trim(rest[k:], " \t") == "" {
				f.n = 0
			}
		}
		return true
	}
	if ok && len(rest) >= 3 && (rest[0] == '`' || rest[0] == '~') {
		ch := rest[0]
		k := countPrefix(rest, ch)
		if k >= 3 && (ch != '`' || !strings.ContainsRune(rest[k:], '`')) {
			f.ch, f.n = ch, k
			return true
		}
	}
	return false
}

// ParseHeadings extracts all ATX headings from Markdown content, skipping YAML
// frontmatter and fenced code blocks, and computes GitHub-exact anchor slugs.
func ParseHeadings(content string) []Heading {
	lines := splitLines(content)
	var headings []Heading
	used := make(map[string]bool)
	var fence fenceTracker

	for i := skipFrontmatter(lines); i < len(lines); i++ {
		if fence.step(lines[i]) {
			continue
		}
		level, raw, ok := parseATXHeading(lines[i])
		if !ok {
			continue
		}
		if text := cleanHeadingText(raw); text != "" {
			headings = append(headings, Heading{
				Level: level,
				Text:  text,
				Slug:  uniqueSlug(text, used),
				Line:  i + 1,
			})
		}
	}
	return headings
}

// RenderTOC formats parsed headings into a Markdown list according to opts.
func RenderTOC(headings []Heading, opts Options) string {
	var filtered []Heading
	minLevel := 7
	for _, h := range headings {
		if h.Level >= opts.MinDepth && h.Level <= opts.MaxDepth {
			filtered = append(filtered, h)
			if h.Level < minLevel {
				minLevel = h.Level
			}
		}
	}
	if len(filtered) == 0 {
		return ""
	}
	marker := "- "
	if opts.Ordered {
		marker = "1. "
	} else if opts.Bullet != "" {
		marker = opts.Bullet + " "
	}

	esc := strings.NewReplacer("[", `\[`, "]", `\]`)
	var b strings.Builder
	for i, h := range filtered {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s%s[%s](#%s)", strings.Repeat("  ", h.Level-minLevel), marker, esc.Replace(h.Text), h.Slug)
	}
	return b.String()
}

// UpdateMarkers replaces the content between <!-- toc --> and <!-- /toc -->
// markers (outside fenced code blocks) with toc.
func UpdateMarkers(content, toc string) (string, bool, error) {
	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	hasTrailingNL := strings.HasSuffix(content, "\n")
	lines := splitLines(content)

	var fence fenceTracker
	startLine, endLine := -1, -1
	for i, line := range lines {
		if fence.step(line) {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "<!-- toc -->":
			if startLine == -1 {
				startLine = i
			}
		case "<!-- /toc -->":
			if startLine != -1 {
				endLine = i
			}
		}
		if endLine != -1 {
			break
		}
	}
	if startLine == -1 {
		return content, false, nil
	}
	if endLine == -1 {
		return content, false, errors.New("found <!-- toc --> without matching <!-- /toc -->")
	}

	out := make([]string, 0, len(lines)+4)
	out = append(out, lines[:startLine+1]...)
	if toc != "" {
		out = append(out, "")
		out = append(out, strings.Split(toc, "\n")...)
		out = append(out, "")
	}
	out = append(out, lines[endLine:]...)

	res := strings.Join(out, eol)
	if hasTrailingNL {
		res += eol
	}
	return res, true, nil
}

// Slugify converts heading text to a GitHub-compatible anchor slug.
func Slugify(text string) string {
	lower := strings.ToLower(strings.TrimSpace(text))
	var b strings.Builder
	b.Grow(len(lower))
	for _, r := range lower {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func uniqueSlug(text string, used map[string]bool) string {
	base := Slugify(text)
	if !used[base] {
		used[base] = true
		return base
	}
	for n := 1; ; n++ {
		if cand := fmt.Sprintf("%s-%d", base, n); !used[cand] {
			used[cand] = true
			return cand
		}
	}
}

func splitLines(content string) []string {
	s := strings.TrimSuffix(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func skipFrontmatter(lines []string) int {
	if len(lines) < 2 || strings.TrimRight(lines[0], " \t") != "---" {
		return 0
	}
	for i := 1; i < len(lines); i++ {
		if t := strings.TrimRight(lines[i], " \t"); t == "---" || t == "..." {
			return i + 1
		}
	}
	return 0
}

func trimUpTo3Spaces(line string) (string, bool) {
	n := countPrefix(line, ' ')
	if n > 3 {
		return line, false
	}
	return line[n:], true
}

func countPrefix(s string, ch byte) int {
	n := 0
	for n < len(s) && s[n] == ch {
		n++
	}
	return n
}

func parseATXHeading(line string) (int, string, bool) {
	rest, ok := trimUpTo3Spaces(line)
	if !ok || len(rest) == 0 || rest[0] != '#' {
		return 0, "", false
	}
	level := countPrefix(rest, '#')
	if level > 6 || (level < len(rest) && rest[level] != ' ' && rest[level] != '\t') {
		return 0, "", false
	}
	text := strings.TrimSpace(rest[level:])
	if trimmed := strings.TrimRight(text, "#"); len(trimmed) < len(text) {
		if trimmed == "" || trimmed[len(trimmed)-1] == ' ' || trimmed[len(trimmed)-1] == '\t' {
			text = strings.TrimSpace(trimmed)
		}
	}
	return level, text, true
}

func cleanHeadingText(raw string) string {
	s := raw
	for {
		next := reRefLink.ReplaceAllString(reImgLink.ReplaceAllString(s, "$1"), "$1")
		if next == s {
			break
		}
		s = next
	}
	s = reHTMLTag.ReplaceAllString(s, "")

	matches := reCodeSpan.FindAllStringSubmatchIndex(s, -1)
	if len(matches) == 0 {
		return strings.TrimSpace(cleanInlinePlain(s))
	}
	var b strings.Builder
	pos := 0
	for _, m := range matches {
		b.WriteString(cleanInlinePlain(s[pos:m[0]]))
		b.WriteString(s[m[2]:m[3]])
		pos = m[1]
	}
	b.WriteString(cleanInlinePlain(s[pos:]))
	return strings.TrimSpace(b.String())
}

func cleanInlinePlain(s string) string {
	s = strings.NewReplacer("**", "", "~~", "", "*", "").Replace(s)
	runes := []rune(s)
	var out []rune
	for i, r := range runes {
		if r == '_' {
			prev := i > 0 && (unicode.IsLetter(runes[i-1]) || unicode.IsNumber(runes[i-1]))
			next := i+1 < len(runes) && (unicode.IsLetter(runes[i+1]) || unicode.IsNumber(runes[i+1]))
			if !prev || !next {
				continue
			}
		}
		out = append(out, r)
	}
	plain := string(out)
	var b strings.Builder
	b.Grow(len(plain))
	for i := 0; i < len(plain); i++ {
		if plain[i] == '\\' && i+1 < len(plain) && strings.ContainsRune("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", rune(plain[i+1])) {
			i++
		}
		b.WriteByte(plain[i])
	}
	return b.String()
}
