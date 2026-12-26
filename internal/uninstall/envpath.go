package uninstall

import (
	"os"
	"regexp"
	"strings"
)

// dropPathEntries removes the wanted entries from a PATH-style value and returns
// the new value with what was dropped. Entries compare case-insensitively without
// trailing separators, as Windows does, and with %VARIABLE% references expanded:
// the registry keeps PATH unexpanded.
func dropPathEntries(value string, drop []string, sep string) (string, []string) {
	want := map[string]bool{}
	for _, d := range drop {
		want[normEntry(d)] = true
	}
	var keep, gone []string
	for _, e := range strings.Split(value, sep) {
		if e != "" && want[normEntry(expandPercent(e))] {
			gone = append(gone, e)
			continue
		}
		keep = append(keep, e)
	}
	return strings.Join(keep, sep), gone
}

func normEntry(e string) string {
	e = strings.ReplaceAll(strings.TrimSpace(e), `\`, "/")
	return strings.ToLower(strings.TrimRight(e, "/"))
}

var percentVar = regexp.MustCompile(`%[^%;]+%`)

// expandPercent replaces %NAME% with the variable's value; an unset one stays.
func expandPercent(s string) string {
	return percentVar.ReplaceAllStringFunc(s, func(m string) string {
		if v := os.Getenv(m[1 : len(m)-1]); v != "" {
			return v
		}
		return m
	})
}
