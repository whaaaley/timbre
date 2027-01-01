package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const data = `{
  "version": 1,
  "theme": "dark.json",
  "grammars": {"small": "small.tmLanguage.json"},
  "pictures": [{"file": "assets/a.svg", "title": "A table", "code": "README.md", "language": "small"}]
}
`

const grammar = `{"name": "small", "scopeName": "source.small", "patterns": [{"match": "\\btable\\b", "name": "keyword.control.small"}]}`

const theme = `{"name": "mine", "type": "dark", "colors": {"editor.background": "#101010", "editor.foreground": "#eeeeee"}, "tokenColors": [{"scope": "keyword", "settings": {"foreground": "#ff0000"}}]}`

func project(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for path, body := range map[string]string{
		"rubric.json": data, "small.tmLanguage.json": grammar, "dark.json": theme,
		"README.md": "# A\n\n```small\ntable User\n```\n", "assets/.keep": "",
	} {
		write(t, path, body)
	}
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func run(t *testing.T, code int, args ...string) (string, string) {
	t.Helper()
	var out, errs bytes.Buffer
	if got := Run(args, &out, &errs); got != code {
		t.Fatalf("%v: exit %d, want %d\n%s%s", args, got, code, out.String(), errs.String())
	}
	return out.String(), errs.String()
}

func TestDrawThenCheck(t *testing.T) {
	project(t)
	if out, errs := run(t, 1, "check"); !strings.Contains(out+errs, "assets/a.svg") {
		t.Fatalf("got %s%s", out, errs)
	}
	run(t, 0, "draw")
	picture, err := os.ReadFile("assets/a.svg")
	if err != nil || !strings.Contains(string(picture), `<g fill="#ff0000">`) || !strings.Contains(string(picture), "<title>A table</title>") {
		t.Fatalf("%v: %s", err, picture)
	}
	run(t, 0, "check")
	write(t, "README.md", "```small\ntable Note\n```\n")
	if out, errs := run(t, 1, "check"); !strings.Contains(out+errs, "assets/a.svg") || !strings.Contains(out+errs, "rubric draw") {
		t.Fatalf("got %s%s", out, errs)
	}
	after, _ := os.ReadFile("assets/a.svg")
	if !bytes.Equal(picture, after) {
		t.Fatal("check wrote a picture")
	}
}

func TestCheckTakesAPictureWithWindowsLineEnds(t *testing.T) {
	project(t)
	run(t, 0, "draw")
	picture, _ := os.ReadFile("assets/a.svg")
	write(t, "assets/a.svg", strings.ReplaceAll(string(picture), "\n", "\r\n"))
	run(t, 0, "check")
}

func TestDrawWritesNothingWhenOnePictureFails(t *testing.T) {
	project(t)
	write(t, "rubric.json", strings.Replace(data, `"language": "small"}`, `"language": "small"}, {"file": "b.svg", "title": "B", "code": "none.go", "language": "go"}`, 1))
	if _, errs := run(t, 2, "draw"); !strings.Contains(errs, "none.go") || !strings.Contains(errs, "next: ") {
		t.Fatalf("got %s", errs)
	}
	if _, err := os.Stat("assets/a.svg"); err == nil {
		t.Fatal("the first picture was written")
	}
}

func TestAMissingFileIsNamed(t *testing.T) {
	for _, missing := range []string{"rubric.json", "small.tmLanguage.json", "dark.json", "README.md"} {
		t.Run(missing, func(t *testing.T) {
			project(t)
			if err := os.Remove(missing); err != nil {
				t.Fatal(err)
			}
			if _, errs := run(t, 2, "draw"); !strings.Contains(errs, missing) || !strings.Contains(errs, "next: ") {
				t.Fatalf("got %s", errs)
			}
		})
	}
}

func TestTheOtherCommands(t *testing.T) {
	if out, _ := run(t, 0, "--version"); !strings.HasPrefix(out, "rubric ") {
		t.Errorf("got %q", out)
	}
	if out, _ := run(t, 0, "help"); !strings.Contains(out, "SYNOPSIS") {
		t.Errorf("got %q", out)
	}
	for _, args := range [][]string{{}, {"paint"}, {"draw", "now"}} {
		if _, errs := run(t, 2, args...); !strings.Contains(errs, "next: ") {
			t.Errorf("%v: got %q", args, errs)
		}
	}
}

func TestDrawKeepsEveryFileItReads(t *testing.T) {
	for name, c := range map[string]struct{ from, to string }{
		"code":    {`"README.md", "language": "small"`, `"real/a.svg", "language": "xml"`},
		"grammar": {`"small.tmLanguage.json"`, `"real/a.svg"`},
	} {
		t.Run(name, func(t *testing.T) {
			project(t)
			if err := os.Mkdir("real", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("real", "linked"); err != nil {
				t.Skip("this system makes no links: ", err)
			}
			write(t, "real/a.svg", grammar)
			write(t, "rubric.json", strings.Replace(strings.Replace(data, "assets/a.svg", "linked/a.svg", 1), c.from, c.to, 1))
			if _, errs := run(t, 2, "draw"); !strings.Contains(errs, "linked/a.svg") || !strings.Contains(errs, "real/a.svg") {
				t.Fatalf("got %s", errs)
			}
			if kept, _ := os.ReadFile("real/a.svg"); string(kept) != grammar {
				t.Fatal("the file was written over")
			}
		})
	}
}

func TestTwoPicturesInOnePlaceAreRefused(t *testing.T) {
	project(t)
	if err := os.Symlink("assets", "linked"); err != nil {
		t.Skip("this system makes no links: ", err)
	}
	one := `{"file": "assets/a.svg", "title": "A table", "code": "README.md", "language": "small"}`
	write(t, "rubric.json", strings.Replace(data, one, one+", "+strings.Replace(one, "assets", "linked", 1), 1))
	for range 2 {
		if _, errs := run(t, 2, "draw"); !strings.Contains(errs, "linked/a.svg") || !strings.Contains(errs, "assets/a.svg") {
			t.Fatalf("got %s", errs)
		}
		write(t, "assets/a.svg", "")
	}
}

func TestAPictureIsNoLink(t *testing.T) {
	for _, target := range []string{"assets/b.svg", "README.md"} {
		project(t)
		if err := os.Symlink(filepath.Join("..", target), "assets/a.svg"); err != nil {
			t.Skip("this system makes no links: ", err)
		}
		before, _ := os.ReadFile(target)
		for _, command := range []string{"draw", "check"} {
			if _, errs := run(t, 2, command); !strings.Contains(errs, "assets/a.svg") || !strings.Contains(errs, "link") {
				t.Fatalf("got %s", errs)
			}
		}
		if after, _ := os.ReadFile(target); !bytes.Equal(before, after) {
			t.Fatalf("%s was written through the link", target)
		}
	}
}
