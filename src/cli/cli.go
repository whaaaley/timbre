// Package cli runs rubric's commands, and alone prints and picks exit codes.
package cli

import (
	"fmt"
	"io"
	"slices"
)

const page = `NAME
    rubric - draws code in color as an SVG

SYNOPSIS
    rubric draw
    rubric check
    rubric --version
    rubric help

DESCRIPTION
    draw writes every SVG that rubric.json in the current folder
    names. The same code gives the same picture on every computer.

    check writes nothing. It fails when an SVG is not what its code
    draws.

    A language is a TextMate grammar, the kind of file that Shiki and
    VS Code read. Rubric comes with Shiki's, and takes the project's
    own.

OPTIONS
    --version, -v
        Print the version rubric was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    everything is drawn, or every picture is up to date
    1    check found a picture that is not
    2    a file could not be read or written, for the reason on stderr

FILES
    rubric.json
        The pictures: file, title, code and language, and the theme
        and grammars they are drawn with.
`

// failure is a reason for no answer, and what to do about it.
type failure struct{ reason, next string }

// Run answers one call of rubric.
func Run(args []string, stdout, stderr io.Writer) int {
	text, code, problem := answer(args)
	if problem != nil {
		fmt.Fprintf(stderr, "rubric: %s\nnext: %s\n", problem.reason, problem.next)
		return code
	}
	if _, err := io.WriteString(stdout, text); err != nil {
		fmt.Fprintf(stderr, "rubric: %v\nnext: make the output writable\n", err)
		return 2
	}
	return 0
}

// answer gives what a call prints, or the exit code of its failure.
func answer(args []string) (text string, code int, problem *failure) {
	switch {
	case len(args) == 0:
		return "", 2, &failure{"no command is given", "run rubric draw, or rubric help for all it does"}
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		return page, 0, nil
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		return "rubric " + version() + "\n", 0, nil
	case len(args) == 1 && args[0] == "draw":
		text, problem = draw()
		return text, 2, problem
	case len(args) == 1 && args[0] == "check":
		code, problem = check()
		return "", code, problem
	case slices.Contains([]string{"draw", "check", "help", "--help", "--version", "-v"}, args[0]):
		return "", 2, &failure{fmt.Sprintf("%s takes nothing after it, but got %q", args[0], args[1]), "run rubric " + args[0]}
	}
	return "", 2, &failure{fmt.Sprintf("%q is no command", args[0]), "run rubric draw, or rubric help for all it does"}
}
