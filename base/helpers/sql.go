package helpers

import "strings"

var likeEscaper = strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

// EscapeLike escapes the LIKE wildcards (% and _) and the escape character (\) in
// user input, so it matches literally. Backslash is the default LIKE escape
// character in both PostgreSQL and MySQL. Pass the result as a bound parameter and
// add any wildcards yourself:
//
//	query.Where("code LIKE ?", helpers.EscapeLike(prefix)+"%")
func EscapeLike(value string) string {
	return likeEscaper.Replace(value)
}
