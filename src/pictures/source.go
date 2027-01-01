package pictures

import (
	"fmt"
	"regexp"
	"strings"
)

// fence is the first or last line of a code block: its indent, its marks and the word after them.
var fence = regexp.MustCompile("^( *)(`{3,}|~{3,})[ \t]*([^ \t`]*)[^`]*$")

func (p Picture) markdown() bool { return strings.HasSuffix(strings.ToLower(p.Code), ".md") }

// Source gives the code of a picture from the text of its file, without the empty lines around it.
func (p Picture) Source(text string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if p.markdown() {
		blocks := blocks(lines, p.Language)
		if len(blocks) < p.Block {
			return "", fmt.Errorf("%s has %d code blocks in %s, and block %d is asked for", p.Code, len(blocks), p.Language, p.Block)
		}
		lines = blocks[p.Block-1]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return "", fmt.Errorf("%s has no code to draw", p.Code)
	}
	return strings.Join(lines, "\n"), nil
}

// blocks gives the lines of each code block whose first line names the language.
func blocks(lines []string, language string) [][]string {
	var found [][]string
	var indent, marks string
	wanted := false
	for _, line := range lines {
		parts := fence.FindStringSubmatch(line)
		if marks == "" {
			if parts != nil {
				indent, marks, wanted = parts[1], parts[2], parts[3] == language
			}
			if marks != "" && wanted {
				found = append(found, nil)
			}
			continue
		}
		if parts != nil && strings.HasPrefix(parts[2], marks) && strings.TrimSpace(line) == parts[2] {
			marks = ""
			continue
		}
		if wanted {
			found[len(found)-1] = append(found[len(found)-1], unindent(line, len(indent)))
		}
	}
	return found
}

// unindent takes away as many spaces as the block's first line had.
func unindent(line string, most int) string {
	spaces := len(line) - len(strings.TrimLeft(line, " "))
	return line[min(spaces, most):]
}
