# mdtoc

[![CI](https://github.com/rfc1180/mdtoc/actions/workflows/ci.yml/badge.svg)](https://github.com/rfc1180/mdtoc/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Fast, zero-dependency Go CLI to generate and CI-check GitHub-compatible Markdown tables of contents.

- **GitHub-exact heading slugs** — handles Unicode, punctuation stripping, inline code/links, and duplicate heading suffixes (`-1`, `-2`).
- **Fence-aware parser** — skips YAML frontmatter and headings or markers inside ```` ``` ```` / `~~~` fenced code blocks.
- **CI staleness checker** — `mdtoc --check` exits `0` when TOC markers are up-to-date and `1` when stale.
- **Zero dependencies** — pure Go standard library, single static binary.

<!-- toc -->

- [Install](#install)
  - [Homebrew](#homebrew)
  - [Go](#go)
  - [Prebuilt binaries](#prebuilt-binaries)
- [Usage](#usage)
  - [Print TOC to stdout](#print-toc-to-stdout)
  - [Update in-place](#update-in-place)
  - [Verify in CI](#verify-in-ci)
- [Flags](#flags)
- [Related](#related)

<!-- /toc -->

## Install

### Homebrew

```sh
brew install rfc1180/tap/mdtoc
```

### Go

```sh
go install github.com/rfc1180/mdtoc@latest
```

### Prebuilt binaries

Download macOS and Linux binaries from [GitHub Releases](https://github.com/rfc1180/mdtoc/releases).

## Usage

### Print TOC to stdout

```sh
$ mdtoc README.md
- [Install](#install)
  - [Homebrew](#homebrew)
  - [Go](#go)
  - [Prebuilt binaries](#prebuilt-binaries)
- [Usage](#usage)
  - [Print TOC to stdout](#print-toc-to-stdout)
  - [Update in-place](#update-in-place)
  - [Verify in CI](#verify-in-ci)
- [Flags](#flags)
- [Related](#related)
```

Or read from `stdin`:

```sh
cat docs/guide.md | mdtoc --max-depth 3
```

### Update in-place

Place `<!-- toc -->` and `<!-- /toc -->` markers in your Markdown file, then run:

```sh
mdtoc -w README.md docs/*.md
```

### Verify in CI

Fail a build when any file's TOC drifts out of sync with its headings:

```sh
$ mdtoc --check README.md docs/*.md
mdtoc: docs/guide.md: TOC is out of date
$ echo $?
1
```

Example GitHub Actions step:

```yaml
- name: Check Markdown TOCs
  run: mdtoc --check README.md docs/*.md
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-w`, `--write` | `false` | Update TOC in-place between `<!-- toc -->` and `<!-- /toc -->` |
| `--check` | `false` | Verify TOC markers are up-to-date (exit `0` clean, `1` stale) |
| `--min-depth` | `2` | Minimum heading level to include (`1`–`6`) |
| `--max-depth` | `4` | Maximum heading level to include (`1`–`6`) |
| `--bullet` | `"-"` | List bullet character (`-` or `*`) |
| `--ordered` | `false` | Use ordered list markers (`1.`) instead of bullets |
| `--version` | `false` | Print version and exit |
| `--help` | `false` | Show usage information |

## Related

- [linkrot](https://github.com/rfc1180/linkrot) — Fast, zero-dependency broken link checker for Markdown files and docs.
- [gitpulse](https://github.com/rfc1180/gitpulse) — Fast, zero-dependency Git repository pulse and activity analyzer.
