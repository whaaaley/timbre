package pictures

import (
	"strings"
	"testing"
)

const good = `{
  "version": 1,
  "theme": "one-dark-pro",
  "grammars": {"small": "grammars/small.json"},
  "pictures": [{"file": "assets/a.svg", "title": "A", "code": "README.md", "language": "small"}]
}`

func TestParseReadsEveryKey(t *testing.T) {
	file, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if file.Theme != "one-dark-pro" || file.Grammars["small"] != "grammars/small.json" || len(file.Pictures) != 1 {
		t.Fatalf("got %+v", file)
	}
	if p := file.Pictures[0]; p.File != "assets/a.svg" || p.Title != "A" || p.Code != "README.md" || p.Language != "small" || p.Block != 1 {
		t.Fatalf("got %+v", p)
	}
}

func TestParseTakesAThemeOfItsOwnAccord(t *testing.T) {
	file, err := Parse([]byte(strings.Replace(good, `"theme": "one-dark-pro",`, "", 1)))
	if err != nil || file.Theme != "one-dark-pro" {
		t.Fatalf("got %q, %v", file.Theme, err)
	}
}

func TestParseNamesWhatIsWrong(t *testing.T) {
	for name, c := range map[string]struct{ from, to, says string }{
		"broken":           {`"version": 1,`, `"version": 1`, "line 3"},
		"another version":  {`"version": 1`, `"version": 2`, "version"},
		"unknown key":      {`"title": "A"`, `"titel": "A"`, "titel"},
		"no title":         {`"title": "A", `, "", "title"},
		"no language":      {`, "language": "small"`, "", "language"},
		"no code":          {`"code": "README.md", `, "", "code"},
		"no svg":           {"assets/a.svg", "assets/a.png", "assets/a.png"},
		"outside":          {"assets/a.svg", "../a.svg", "../a.svg"},
		"root":             {`"README.md"`, `"/etc/passwd"`, "/etc/passwd"},
		"grammar outside":  {"grammars/small.json", "../small.json", "../small.json"},
		"theme outside":    {"one-dark-pro", "../dark.json", "../dark.json"},
		"block below one":  {`"title": "A"`, `"title": "A", "block": -1`, "block"},
		"block without md": {`"code": "README.md"`, `"code": "a.go", "block": 2`, "block"},
		"twice": {`"pictures": [`, `"pictures": [{"file": "assets/A.svg", "title": "A", "code": "a.go", "language": "go"}, `,
			"assets/a.svg"},
		"over its own code": {`"code": "README.md"`, `"code": "assets/A.svg"`, "would take the place"},
		"over another's code": {`"pictures": [`, `"pictures": [{"file": "b.svg", "title": "B", "code": "assets/a.svg", "language": "xml"}, `,
			"would take the place"},
		"over a grammar": {"grammars/small.json", "assets/A.svg", "would take the place"},
		"no pictures":    {`{"file": "assets/a.svg", "title": "A", "code": "README.md", "language": "small"}`, "", "pictures"},
		"text after":     {"}]\n}", "}]\n} {}", "after"},
	} {
		t.Run(name, func(t *testing.T) {
			text := strings.Replace(good, c.from, c.to, 1)
			if text == good {
				t.Fatal("the case changes nothing")
			}
			if _, err := Parse([]byte(text)); err == nil || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("want an error with %q, got %v", c.says, err)
			}
		})
	}
}

func source(t *testing.T, p Picture, text string) string {
	t.Helper()
	got, err := p.Source(text)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestSourceTakesAWholeFile(t *testing.T) {
	if got := source(t, Picture{Code: "a.go", Language: "go", Block: 1}, "package a\r\n\n\tx\n\n"); got != "package a\n\n\tx" {
		t.Fatalf("got %q", got)
	}
}

const page = "# A\n\n```sh\nls\n```\n\n````md\n```small\nnot this\n```\n````\n\n```small\none\n\n  two\n```\n\n  ~~~small title\n  three\n    four\n  ~~~\n"

func TestSourceTakesABlockOfAMarkdownFile(t *testing.T) {
	if got := source(t, Picture{Code: "README.md", Language: "small", Block: 1}, page); got != "one\n\n  two" {
		t.Fatalf("got %q", got)
	}
	if got := source(t, Picture{Code: "README.md", Language: "small", Block: 2}, page); got != "three\n  four" {
		t.Fatalf("got %q", got)
	}
}

func TestSourceSaysWhichBlockIsMissing(t *testing.T) {
	_, err := Picture{Code: "README.md", Language: "small", Block: 3}.Source(page)
	if err == nil || !strings.Contains(err.Error(), "README.md") || !strings.Contains(err.Error(), "small") || !strings.Contains(err.Error(), "2") {
		t.Fatalf("got %v", err)
	}
	if _, err := (Picture{Code: "a.go", Language: "go", Block: 1}).Source("\n \n"); err == nil {
		t.Fatal("an empty file has no code to draw")
	}
}

func TestSourceReadsMarkdownAsAPageShowsIt(t *testing.T) {
	first := Picture{Code: "README.md", Language: "small", Block: 1}
	for name, text := range map[string]string{
		"an indented example":  "Write it so:\n\n    ```small\n    not this\n    ```\n\n```small\none\n  two\n```\n",
		"a list":               "1. First\n\n    ```small\n    one\n      two\n    ```\n",
		"a quote":              "> ```small\n> one\n>   two\n> ```\n",
		"a comment":            "<!--\n```small\nnot this\n```\n-->\n\n```small\none\n  two\n```\n",
		"a fold":               "<details>\n<summary>Text</summary>\n\n```small\none\n  two\n```\n\n</details>\n",
		"no end":               "```small\none\n  two\n",
		"line ends of Windows": "```small\r\none\r\n  two\r\n```\r\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got := source(t, first, text); got != "one\n  two" {
				t.Fatalf("got %q", got)
			}
		})
	}
	if got := source(t, first, "```small\n\tone\n\n\t\ttwo\n```\n"); got != "\tone\n\n\t\ttwo" {
		t.Fatalf("got %q", got)
	}
}
