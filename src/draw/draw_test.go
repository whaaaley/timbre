package draw

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/whaaaley/timbre/src/colors"
)

var page = colors.Page{Background: "#101010", Lines: [][]colors.Piece{
	{{Text: "a", Color: "#ff0000"}, {Text: " ==\tb", Color: "#eeeeee"}},
	{},
	{{Text: "aa", Color: "#ff0000"}},
}}

func svg(t *testing.T, title string, page colors.Page) string {
	t.Helper()
	got, err := SVG(title, page)
	if err != nil {
		t.Fatal(err)
	}
	for reader := xml.NewDecoder(strings.NewReader(got)); ; {
		if _, err := reader.Token(); err == io.EOF {
			return got
		} else if err != nil {
			t.Fatalf("%v in %s", err, got)
		}
	}
}

func TestEachLetterStandsWhereItIsInTheCode(t *testing.T) {
	got := svg(t, "A", page)
	for _, want := range []string{
		`<g fill="#ff0000">`, `<g fill="#eeeeee">`, `fill="#101010"`,
		`<use href="#u61" x="0" y="0"/>`, `<use href="#u3d" x="1200" y="0"/>`, `<use href="#u3d" x="1800" y="0"/>`,
		`<use href="#u62" x="4800" y="0"/>`,
		`<use href="#u61" x="0" y="3000"/>`, `<use href="#u61" x="600" y="3000"/>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%s is missing in %s", want, got)
		}
	}
	if n := strings.Count(got, "<path"); n != 3 {
		t.Errorf("a, b and = are three shapes, got %d", n)
	}
	if n := strings.Count(got, "<use"); n != 6 {
		t.Errorf("six letters are drawn, got %d", n)
	}
}

func TestTheTitleIsReadAloud(t *testing.T) {
	got := svg(t, `a < b & "c"`, page)
	if !strings.Contains(got, `role="img"`) || !strings.Contains(got, "<title>a &lt; b &amp; ") {
		t.Fatalf("got %s", got)
	}
}

func TestTheSamePageGivesTheSameBytes(t *testing.T) {
	first := svg(t, "A", page)
	for range 20 {
		if svg(t, "A", page) != first {
			t.Fatal("two drawings differ")
		}
	}
}

func TestALetterWithoutAShapeNamesItsPlace(t *testing.T) {
	_, err := SVG("A", colors.Page{Background: "#101010", Lines: [][]colors.Piece{{}, {{Text: "a 😀", Color: "#ffffff"}}}})
	if err == nil || !strings.Contains(err.Error(), "line 2") || !strings.Contains(err.Error(), "😀") {
		t.Fatalf("got %v", err)
	}
}
