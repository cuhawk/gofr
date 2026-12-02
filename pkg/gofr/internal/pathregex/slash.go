// Package pathregex holds regexp checks shared by RBAC route matching and resolution.
package pathregex

import (
	"regexp/syntax"
	"slices"
)

// AdmitsSlash reports whether the regexp pattern can match a string containing "/". It looks only
// at which characters the pattern names, so it can answer "yes" for a pattern that never actually
// produces one; that only makes the check stricter.
func AdmitsSlash(pattern string) bool {
	re, err := syntax.Parse(pattern, syntax.Perl)
	if err != nil {
		return false
	}

	return regexpAdmits(re, '/')
}

// regexpAdmits reports whether re names r anywhere: as a literal, in a character class, or through
// a wildcard.
func regexpAdmits(re *syntax.Regexp, r rune) bool {
	if re.Op == syntax.OpAnyChar || re.Op == syntax.OpAnyCharNotNL {
		return true
	}

	if re.Op == syntax.OpLiteral {
		return slices.Contains(re.Rune, r)
	}

	if re.Op == syntax.OpCharClass {
		// Rune holds the class as inclusive [lo, hi] pairs.
		for i := 0; i+1 < len(re.Rune); i += 2 {
			if re.Rune[i] <= r && r <= re.Rune[i+1] {
				return true
			}
		}

		return false
	}

	for _, sub := range re.Sub {
		if regexpAdmits(sub, r) {
			return true
		}
	}

	return false
}
