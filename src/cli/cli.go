// Package cli runs timbre's commands, and alone prints and picks exit codes.
package cli

import (
	"fmt"
	"io"
	"slices"
)

const page = `NAME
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
`

// failure is a reason for no answer, and what to do about it.
type failure struct{ reason, next string }

// Run answers one call of timbre.
func Run(args []string, stdout, stderr io.Writer) int {
	text, code, problem := answer(args)
	if problem != nil {
		fmt.Fprintf(stderr, "timbre: %s\nnext: %s\n", problem.reason, problem.next)
		return code
	}
	if _, err := io.WriteString(stdout, text); err != nil {
		fmt.Fprintf(stderr, "timbre: %v\nnext: make the output writable\n", err)
		return 2
	}
	return 0
}

// answer gives what a call prints, or the exit code of its failure.
func answer(args []string) (text string, code int, problem *failure) {
	switch {
	case len(args) == 0:
		return "", 2, &failure{"no command is given", "run timbre draw, or timbre help for all it does"}
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		return page, 0, nil
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		return "timbre " + version() + "\n", 0, nil
	case len(args) == 1 && args[0] == "draw":
		text, problem = draw()
		return text, 2, problem
	case len(args) == 1 && args[0] == "check":
		code, problem = check()
		return "", code, problem
	case slices.Contains([]string{"draw", "check", "help", "--help", "--version", "-v"}, args[0]):
		return "", 2, &failure{fmt.Sprintf("%s takes nothing after it, but got %q", args[0], args[1]), "run timbre " + args[0]}
	}
	return "", 2, &failure{fmt.Sprintf("%q is no command", args[0]), "run timbre draw, or timbre help for all it does"}
}
