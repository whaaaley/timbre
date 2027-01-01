package letters

import (
	"regexp"
	"strings"
	"testing"
)

func TestEveryPrintableLetterHasAShape(t *testing.T) {
	path := regexp.MustCompile(`^(M-?\d+ -?\d+([LQ]-?\d+ -?\d+( -?\d+ -?\d+)?)+Z)+$`)
	for letter := '!'; letter <= '~'; letter++ {
		shape, err := Shape(letter)
		if err != nil || !path.MatchString(shape) {
			t.Fatalf("%q: %q, %v", letter, shape, err)
		}
	}
}

func TestLettersDiffer(t *testing.T) {
	a, _ := Shape('a')
	b, _ := Shape('é')
	if a == b || a == "" {
		t.Fatalf("got %q and %q", a, b)
	}
}

func TestALetterTheFontLacksIsNamed(t *testing.T) {
	if _, err := Shape('😀'); err == nil || !strings.Contains(err.Error(), "😀") || !strings.Contains(err.Error(), "U+1F600") {
		t.Fatalf("got %v", err)
	}
}
