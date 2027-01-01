package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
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
	cacheIn(t, t.TempDir())
	t.Chdir(t.TempDir())
	for path, body := range map[string]string{
		"timbre.json": data, "small.tmLanguage.json": grammar, "dark.json": theme,
		"README.md": "# A\n\n```small\ntable User\n```\n", "assets/.keep": "",
	} {
		write(t, path, body)
	}
}

// cacheIn has each system's own setting for where programs keep what they can make again name this folder.
func cacheIn(t *testing.T, folder string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", folder)
	t.Setenv("LocalAppData", folder)
	t.Setenv("HOME", folder)
}

func TestTheEngineIsKeptForTheNextRun(t *testing.T) {
	project(t)
	kept, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	run(t, 0, "draw")
	if files, err := os.ReadDir(filepath.Join(kept, "timbre")); err != nil || len(files) == 0 {
		t.Fatalf("nothing is kept: %v", err)
	}
	run(t, 0, "check")
}

func TestDrawWorksWhereNothingCanBeKept(t *testing.T) {
	project(t)
	folder := t.TempDir()
	cacheIn(t, folder)
	kept, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(kept, "timbre"), "a file in the folder's place")
	run(t, 0, "draw")
	for _, name := range []string{"XDG_CACHE_HOME", "LocalAppData", "HOME"} {
		t.Setenv(name, "")
	}
	run(t, 0, "check")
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
	if out, errs := run(t, 1, "check"); !strings.Contains(out+errs, "assets/a.svg") || !strings.Contains(out+errs, "timbre draw") {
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
	write(t, "timbre.json", strings.Replace(data, `"language": "small"}`, `"language": "small"}, {"file": "b.svg", "title": "B", "code": "none.go", "language": "go"}`, 1))
	if _, errs := run(t, 2, "draw"); !strings.Contains(errs, "none.go") || !strings.Contains(errs, "next: ") {
		t.Fatalf("got %s", errs)
	}
	if _, err := os.Stat("assets/a.svg"); err == nil {
		t.Fatal("the first picture was written")
	}
}

func TestAMissingFileIsNamed(t *testing.T) {
	for _, missing := range []string{"timbre.json", "small.tmLanguage.json", "dark.json", "README.md"} {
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
	if out, _ := run(t, 0, "--version"); !strings.HasPrefix(out, "timbre ") {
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

func TestNoPathGoesThroughALink(t *testing.T) {
	for name, c := range map[string]struct{ link, from, to string }{
		"a picture's folder": {"linked", "assets/a.svg", "linked/a.svg"},
		"a picture":          {"linked.svg", "assets/a.svg", "linked.svg"},
		"code":               {"linked", `"README.md"`, `"linked/README.md"`},
		"a grammar":          {"linked", `"small.tmLanguage.json"`, `"linked/small.json"`},
		"a theme":            {"linked", `"dark.json"`, `"linked/dark.json"`},
	} {
		t.Run(name, func(t *testing.T) {
			outside := t.TempDir()
			project(t)
			if err := os.Symlink(outside, c.link); err != nil {
				t.Skip("this system makes no links: ", err)
			}
			write(t, "timbre.json", strings.Replace(data, c.from, c.to, 1))
			for _, command := range []string{"draw", "check"} {
				if _, errs := run(t, 2, command); !strings.Contains(errs, c.link+" is a link") {
					t.Fatalf("got %s", errs)
				}
			}
			if left, err := os.ReadDir(outside); err != nil || len(left) > 0 {
				t.Fatalf("%v, %v was written outside the project", err, left)
			}
		})
	}
}

func TestDrawLeavesAnotherNameOfTheSameFileAlone(t *testing.T) {
	project(t)
	write(t, "kept.txt", "mine")
	if err := os.Link("kept.txt", "assets/a.svg"); err != nil {
		t.Skip("this system makes no second names: ", err)
	}
	run(t, 0, "draw")
	if kept, _ := os.ReadFile("kept.txt"); string(kept) != "mine" {
		t.Fatal("the file was written over by its other name")
	}
	run(t, 0, "check")
}

func TestDrawLeavesAFolderInAPicturesPlace(t *testing.T) {
	project(t)
	if err := os.Mkdir("assets/a.svg", 0o755); err != nil {
		t.Fatal(err)
	}
	if _, errs := run(t, 2, "draw"); !strings.Contains(errs, "assets/a.svg") {
		t.Fatalf("got %s", errs)
	}
	if info, err := os.Stat("assets/a.svg"); err != nil || !info.IsDir() {
		t.Fatalf("the folder is gone: %v", err)
	}
	if left, _ := os.ReadDir("assets"); len(left) != 2 {
		t.Fatalf("something was left behind: %v", left)
	}
}

func TestWithoutAThemeTheBackgroundIsTimbresOwn(t *testing.T) {
	project(t)
	for theme, want := range map[string]string{"": `fill="#181c20"`, `"theme": "one-dark-pro",`: `fill="#282c34"`, `"theme": "dark.json",`: `fill="#101010"`} {
		write(t, "timbre.json", strings.Replace(data, `"theme": "dark.json",`, theme, 1))
		run(t, 0, "draw")
		if picture, _ := os.ReadFile("assets/a.svg"); !strings.Contains(strings.ToLower(string(picture)), want) {
			t.Errorf("%q: want %s in %.700s", theme, want, picture)
		}
	}
}

func TestDrawGivesAChangedPictureANewAddress(t *testing.T) {
	project(t)
	body := "# A\r\n\n<img src=\"assets/a.svg?v=0\"> ![](assets/a.svg?v=) ![](other/assets/a.svg?v=1) [b](assets/a.svg)\n\n```small\ntable User\n```\n"
	address := regexp.MustCompile(`"assets/a\.svg\?v=([0-9a-f]{8})"> !\[\]\(assets/a\.svg\?v=([0-9a-f]{8})\) !\[\]\(other/assets/a\.svg\?v=1\) \[b\]\(assets/a\.svg\)`)
	last := ""
	for _, name := range []string{"User", "Note"} {
		write(t, "README.md", strings.Replace(body, "User", name, 1))
		if _, errs := run(t, 1, "check"); !strings.Contains(errs, "README.md") {
			t.Fatalf("got %s", errs)
		}
		run(t, 0, "draw")
		run(t, 0, "check")
		page, _ := os.ReadFile("README.md")
		found := address.FindStringSubmatch(string(page))
		if found == nil || found[1] != found[2] || found[1] == last || !strings.HasPrefix(string(page), "# A\r\n\n<img") {
			t.Fatalf("after %q: got %s", last, page)
		}
		last = found[1]
	}
}

func TestDrawWorksWithoutAReadme(t *testing.T) {
	project(t)
	write(t, "rename.small", "table User\n")
	write(t, "timbre.json", strings.Replace(data, "README.md", "rename.small", 1))
	if err := os.Remove("README.md"); err != nil {
		t.Fatal(err)
	}
	run(t, 0, "draw")
	run(t, 0, "check")
}
