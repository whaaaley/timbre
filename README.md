<h1 align="center">timbre</h1>

<p align="center">
  <a href="https://github.com/whaaaley/timbre/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/timbre/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/timbre"><img src="https://pkg.go.dev/badge/github.com/whaaaley/timbre.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Shows code in color where a page can't, in any language.**

GitHub colors the code in a README, but only in the languages it knows. Code in a new language, or one of your own, stays gray.

Timbre draws such code as an SVG. You bring the grammar of the language, and a check fails while a picture shows old code.

<img src="assets/example.svg?v=bec1ff2c" alt="A bread recipe in a made-up language, in color">

<details>
<summary>The same code as text</summary>

```recipe
recipe "White bread" for 8

  take 500 g flour
  take 350 ml water   # as warm as your hand
  take 10 g salt

  mix flour, water, salt
  rest 12 h
  bake 45 min at 230 C
```

</details>

This language is made up. [Its grammar](examples/recipe.tmLanguage.json) is five lines of patterns.

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.21 or later, run:

```sh
go install github.com/whaaaley/timbre@latest
timbre --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.

### First run

In an empty folder, save this as `timbre.json`:

```json
{
  "version": 1,
  "pictures": [
    { "file": "hello.svg", "title": "Hello in Go", "code": "hello.go", "language": "go" }
  ]
}
```

Save this as `hello.go`:

```go
package main

func main() { println("hello") }
```

Then draw it, and open `hello.svg` in a browser:

```sh
timbre draw
```

For a language of your own, add its grammar: `"grammars": { "recipe": "recipe.tmLanguage.json" }`.

## Background

GitHub takes a language in once many projects use it, and until then its code has no color there.
A README can't color it by itself either: GitHub removes styles and scripts, and shows an SVG as a picture, which can load no font.
So timbre draws each letter as a shape, and the picture looks the same everywhere.

Timbre is the color of a sound: what tells a flute from a violin on the same note.

## Usage

`timbre help` prints this page, and `timbre --help` prints the same.

```
NAME
    timbre - draws code in color as an SVG

SYNOPSIS
    timbre draw
    timbre check
    timbre --version
    timbre help

DESCRIPTION
    draw writes every SVG that timbre.json in the current folder
    names. The same code gives the same picture on every computer.
    Where README.md shows one with ?v= behind its address, a mark of
    the picture goes there, so that no page shows an old copy.

    check writes nothing. It fails when an SVG is not what its code
    draws, or when README.md shows one by an old address.

    A language is a TextMate grammar, the kind of file that Shiki and
    VS Code read. Timbre comes with Shiki's, and takes the project's
    own.

OPTIONS
    --version, -v
        Print the version timbre was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    everything is drawn, or every picture is up to date
    1    check found a picture that is not
    2    a file could not be read or written, for the reason on stderr

FILES
    timbre.json
        The pictures: file, title, code and language, and the theme
        and grammars they are drawn with.
```

## What it does

**Any language.** A language is a [TextMate grammar](https://macromates.com/manual/en/language_grammars), the file that Shiki and VS Code read too. Timbre brings Shiki's grammars and takes yours.

**Code from where it stands.** `code` names a source file, or a `.md` file whose code block is drawn, so nobody keeps a second copy.

**No old pictures.** `timbre check` draws again without writing, and fails when a picture differs.

**No cached pictures.** End a picture's address in your README with `?v=`, and `timbre draw` puts a mark of its content there, so a page that keeps pictures for a while shows a changed one at once.

**Any theme.** `theme` names one of Shiki's or a VS Code theme of your own, and its background comes with it, so one picture suits a light and a dark page.

**Letters as they are typed.** JetBrains Mono is drawn without joined letters: `==` stays two signs.

Nobody can select code in a picture, so keep the text in the README too, folded away as it is above. [The reference](docs/reference.md) shows how, and lists every key.

## Performance

`scripts/bench` times timbre's newest tag against [freeze](https://github.com/charmbracelet/freeze) and [codesnap](https://github.com/codesnap-rs/codesnap), and takes the path of codesnap's program:

```sh
scripts/bench "$(command -v codesnap)"
```

It needs [hyperfine](https://github.com/sharkdp/hyperfine) and GNU time, which macOS names `gtime`.
It refuses to start while the one-minute load is above 1.5, unless `BENCH_ANY_LOAD=1` is set.

### Time

<img src="assets/results-time.svg" width="100%" alt="Time of timbre, freeze and codesnap to draw 100 lines of Go">

Each tool draws the same 100 lines of Go as an SVG, 40 times in turn.
The median is 51 ms for timbre, 46 ms for freeze and 615 ms for codesnap. Timbre and freeze are close: a run just before had them at 44 and 45 ms.

Time and memory were measured on December 31, 2026, with timbre v0.2.1, on a computer that was in use.

The very first picture takes timbre about 0.2 s longer, and isn't counted: it makes the engine that reads grammars then, and keeps it in your cache folder, such as `~/.cache/timbre`.

### Memory

<img src="assets/results-memory.svg" width="100%" alt="Peak memory of timbre, freeze and codesnap drawing 100 lines of Go">

Memory is the peak of one run.
The median is 18.1 MiB for timbre, 20.8 for freeze and 55.7 for codesnap.

### Size

<img src="assets/results-size.svg" width="100%" alt="Lines of code of timbre, freeze and codesnap">

The chart counts each project's own code, Go for timbre and freeze and Rust for codesnap, without tests, blanks, comments or the libraries it uses.
Freeze and codesnap also draw windows and other kinds of pictures, which their counts include.
[Stave](https://github.com/whaaaley/stave) draws the charts from `charts.json`, and `stave count` counts the lines again.

## Compared with others

[Freeze](https://github.com/charmbracelet/freeze) and [codesnap](https://github.com/codesnap-rs/codesnap) draw code as a picture too, for a post or a slide:

```
                                Timbre             Freeze          Codesnap
A language of your own          yes, by a grammar  no              no
Takes a code block of a README  yes                no              no
Finds a picture that is old     yes                no              no
Pictures                        SVG                SVG, PNG, WebP  SVG, PNG
Letters in the SVG              shapes             text            a PNG inside
SVG of the 100 lines            110 KB             389 KB          3.7 MB
Window frame, shadow, numbers   no                 yes             yes
```

Choose freeze or codesnap for one good-looking picture of code in a known language.

## Project structure

```
main.go                entry point
timbre.json            the picture at the top
src/
  cli/                 the command, its usage page and its exit codes
  pictures/            the form of timbre.json, and the code of each picture
  colors/              the color of each part of the code
  letters/             JetBrains Mono, with its license, and the shape of each letter
  draw/                code in color as an SVG
bench/                 the program scripts/bench times the three tools with
docs/
  reference.md         the settings, the commands and the look
examples/              the grammar of a made-up language
SKILL.md               rules for coding agents that change a picture
AGENTS.md              links to this README, for coding agents
CLAUDE.md              links to this README, for Claude Code
.canon/                timbre's rules, checked by canon
.canon-shared/         the canon rules shared word for word with the sibling projects
.hooks/                the maintainer's Git hooks
.parity/               which files timbre keeps in step with its sibling projects
.gitattributes         checks every text file out with LF line endings, on every platform
charts.json            the numbers behind each chart, from which stave draws it
assets/
  example.svg          the picture at the top
  results-time.svg     the time chart above
  results-memory.svg   the memory chart above
  results-size.svg     the lines-of-code chart above
scripts/
  check                runs the lint, test and rule checks
  bench                times timbre against freeze and codesnap
.github/workflows/     the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive, dogtag, and the pictures
scripts/check test       # go test ./...
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names `assets/example.svg`, its code or the drawing changed: `go run . draw` draws it again.
When it names a chart, that no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.3 count` draws it again.

[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `scripts/check lint` runs it: `go run github.com/whaaaley/dogtag@v0.5.0`.
[Canon](https://github.com/whaaaley/canon) is a separate tool, and has to be installed.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases timbre with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Timbre is written in Go with these dependencies:

- `github.com/frostybee/nuri`, a Go version of Shiki, reads grammars and themes, and brings Shiki's own.
- `github.com/yuin/goldmark` finds the code blocks of a `.md` file.
- `golang.org/x/image` reads the outlines of the font.

Files that end in `_edge.go` reach outside the program, and no other does. `gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Window frames, shadows and line numbers.** The picture shows the code, and nothing beside it.
- **Other fonts.** One font looks the same in every project.
- **Bold and italic.** Every letter has the same weight, also where a theme asks for another.

## Common issues

### The language isn't known

```
timbre: hello.svg: no grammar is called "recipe"
```

**Why:** Neither Shiki nor your `timbre.json` has a grammar with that name.

**Fix:** Add it under `grammars`:

```json
"grammars": { "recipe": "recipe.tmLanguage.json" }
```

### The code has an emoji

```
timbre: hello.svg: line 1: JetBrains Mono has no letter '😀', U+1F600
```

**Why:** Every letter is drawn from that font, which has no emoji.

**Fix:** Take it out of the code that is shown.

## License

Timbre is released under the [MIT license](LICENSE).
JetBrains Mono in `src/letters` has its own, the [SIL Open Font License](src/letters/JetBrainsMono-OFL.txt).
