package colors

import (
	"strings"
	"testing"
)

const grammar = `{"name": "small", "scopeName": "source.small", "patterns": [
  {"match": "\\btable\\b", "name": "keyword.control.small"},
  {"begin": "\"", "end": "\"", "name": "string.quoted.double.small"}]}`

const theme = `{"name": "mine", "type": "dark", "colors": {"editor.background": "#101010", "editor.foreground": "#eeeeee"}, "tokenColors": [
  {"scope": "keyword.control", "settings": {"foreground": "#ff0000"}},
  {"scope": "string", "settings": {"foreground": "#00ff00"}}]}`

func paint(t *testing.T, name string, own Own, code, language string) Page {
	t.Helper()
	painter, err := New(name, own, "")
	if err != nil {
		t.Fatal(err)
	}
	defer painter.Close()
	page, err := painter.Paint(code, language)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func text(page Page) string {
	var lines []string
	for _, line := range page.Lines {
		var all strings.Builder
		for _, piece := range line {
			all.WriteString(piece.Text)
		}
		lines = append(lines, all.String())
	}
	return strings.Join(lines, "\n")
}

func colorOf(t *testing.T, page Page, word string) string {
	t.Helper()
	for _, line := range page.Lines {
		for _, piece := range line {
			if strings.Contains(piece.Text, word) {
				return piece.Color
			}
		}
	}
	t.Fatalf("%q is not in %+v", word, page)
	return ""
}

func TestPaintTakesTheProjectsOwnGrammarAndTheme(t *testing.T) {
	code := "table User\n\n  name \"a table\""
	page := paint(t, "mine.json", Own{Grammars: map[string][]byte{"small": []byte(grammar)}, Theme: []byte(theme)}, code, "small")
	if page.Background != "#101010" || text(page) != code {
		t.Fatalf("got %+v", page)
	}
	for word, want := range map[string]string{"table": "#ff0000", "User": "#eeeeee", "a table": "#00ff00"} {
		if got := colorOf(t, page, word); !strings.EqualFold(got, want) {
			t.Errorf("%s: got %s, want %s", word, got, want)
		}
	}
}

func TestPaintKnowsShikisLanguagesAndThemes(t *testing.T) {
	code := "func main() { return \"<a> & b\" } // 1"
	for _, language := range []string{"go", "typescript", "haskell"} {
		if page := paint(t, "one-dark-pro", Own{}, code, language); text(page) != code || page.Background == "" {
			t.Errorf("%s: got %+v", language, page)
		}
	}
	page := paint(t, "one-dark-pro", Own{}, code, "go")
	if colorOf(t, page, "func") == colorOf(t, page, "main") {
		t.Error("a keyword has the color of a name")
	}
}

func TestAnUnknownNameIsRefused(t *testing.T) {
	if _, err := New("no-theme", Own{}, ""); err == nil || !strings.Contains(err.Error(), "no-theme") {
		t.Errorf("got %v", err)
	}
	painter, err := New("one-dark-pro", Own{}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer painter.Close()
	if _, err := painter.Paint("a", "no-language"); err == nil || !strings.Contains(err.Error(), "no-language") {
		t.Errorf("got %v", err)
	}
}

func TestABrokenGrammarOrThemeIsRefused(t *testing.T) {
	for name, own := range map[string]Own{
		"small":     {Grammars: map[string][]byte{"small": []byte("{")}, Theme: []byte(theme)},
		"mine.json": {Theme: []byte("{")},
	} {
		painter, err := New("mine.json", own, "")
		if err == nil {
			_, err = painter.Paint("table", "small")
			painter.Close()
		}
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTheProjectsGrammarGoesBeforeShikis(t *testing.T) {
	for _, language := range []string{"js", "javascript", "go"} {
		for _, scope := range []string{"source.small", "source.js", "source.go"} {
			own := Own{Grammars: map[string][]byte{language: []byte(strings.ReplaceAll(grammar, "source.small", scope))}, Theme: []byte(theme)}
			if got := colorOf(t, paint(t, "mine.json", own, "table User", language), "table"); !strings.EqualFold(got, "#ff0000") {
				t.Errorf("%s as %s: got %s", language, scope, got)
			}
		}
	}
}

func TestAThemeMayHoldNothingButTheEditorsColors(t *testing.T) {
	plain := `{"type": "dark", "colors": {"editor.background": "#101010", "editor.foreground": "#eeeeee"}}`
	page := paint(t, "mine.json", Own{Theme: []byte(plain)}, "func a", "go")
	if page.Background != "#101010" || colorOf(t, page, "func") != "#eeeeee" {
		t.Fatalf("got %+v", page)
	}
}
