package keyboard

import "strings"

// ProcessEscapes replaces literal escape sequences in s with their actual characters.
// Supports \n (newline), \t (tab), and \\ (backslash).
func ProcessEscapes(s string) string {
	r := strings.NewReplacer(`\\`, "\x00", `\n`, "\n", `\t`, "\t")
	s = r.Replace(s)
	return strings.ReplaceAll(s, "\x00", `\`)
}
