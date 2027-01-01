package pictures

import (
	"path"
	"regexp"
	"strings"
)

// A path has to mean one file on every system, so it is held to the names that Linux, macOS and Windows all take, whichever this is.
var (
	plainPath = regexp.MustCompile(`^\.?[A-Za-z0-9_-][A-Za-z0-9._ -]*(/\.?[A-Za-z0-9_-][A-Za-z0-9._ -]*)*$`)
	reserved  = regexp.MustCompile(`(?i)(^|/)(con|prn|aux|nul|com[0-9]|lpt[0-9]) *(\.|/|$)`)
	loose     = regexp.MustCompile(`[. ](/|$)`)
)

func portable(file string) bool {
	return plainPath.MatchString(file) && path.Clean(file) == file && !reserved.MatchString(file) && !loose.MatchString(file)
}

// clash says whether two paths are one file on macOS or Windows, or one lies below the other.
func clash(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	return a == b || strings.HasPrefix(a, b+"/") || strings.HasPrefix(b, a+"/")
}
