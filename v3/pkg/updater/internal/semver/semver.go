// Package semver wraps golang.org/x/mod/semver with a small, provider-friendly
// interface. Providers (GitHub Releases, AppCast, keygen.sh) all need the same
// "is the just-fetched tag newer than the running version" comparison; before
// this package each rolled its own hand-tuned numeric-segment comparator with
// subtly wrong prerelease handling.
//
// All exported helpers tolerate the conventional leading "v"/"V" prefix.
package semver

import (
	"strconv"
	"strings"

	xsemver "golang.org/x/mod/semver"
)

// TrimPrefix strips a leading "v" or "V" from tag — the conventional release
// tag form used by GitHub, Sparkle AppCast, and most Go projects.
func TrimPrefix(tag string) string {
	if strings.HasPrefix(tag, "v") || strings.HasPrefix(tag, "V") {
		return tag[1:]
	}
	return tag
}

// Compare returns -1, 0, or +1 reflecting whether a < b, a == b, or a > b
// under SemVer 2.0.0 precedence rules. Either input may include the
// conventional leading "v"/"V".
//
// SemVer rules to keep in mind for callers:
//   - Build metadata (+...) is ignored.
//   - A prerelease ("-rc.1", "-alpha") is *lower* precedence than the
//     corresponding release.
//   - Invalid semver strings are all equal to each other and less than every
//     valid semver string, matching x/mod/semver's stable behaviour.
//
// Two versions that are not both semver but are both dotted runs of numbers
// (CalVer such as "2026.10.19" and "2026.10.19.2") compare number by number,
// a missing number counting as zero. Either may end in a prerelease suffix
// ("2026.01.05-rc.1"), which ranks below the same numbers without one.
func Compare(a, b string) int {
	ca, cb := canonical(a), canonical(b)
	if !(xsemver.IsValid(ca) && xsemver.IsValid(cb)) {
		na, pa, oka := calver(TrimPrefix(a))
		nb, pb, okb := calver(TrimPrefix(b))
		if oka && okb {
			if c := compareDotted(na, nb); c != 0 {
				return c
			}
			return comparePrerelease(pa, pb)
		}
	}
	return xsemver.Compare(ca, cb)
}

// calver reads "2026.01.05-rc.1" as its numbers and its prerelease suffix.
func calver(s string) ([]int, string, bool) {
	s, pre, _ := strings.Cut(s, "-")
	n, ok := dotted(s)
	return n, pre, ok
}

// comparePrerelease orders two suffixes by SemVer's rules, where none at all
// is the release itself and ranks highest.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	return xsemver.Compare("v0.0.0-"+a, "v0.0.0-"+b)
}

// dotted reads "2026.10.19.2" as its numbers.
func dotted(s string) ([]int, bool) {
	if s == "" {
		return nil, false
	}
	parts := strings.Split(s, ".")
	out := make([]int, len(parts))
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return nil, false
		}
		out[i] = n
	}
	return out, true
}

func compareDotted(a, b []int) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// IsNewer reports whether tag is strictly newer than current. Returns false
// when tag is empty or equal to current; returns true when tag is non-empty
// and current is empty.
func IsNewer(tag, current string) bool {
	if TrimPrefix(tag) == "" {
		return false
	}
	if TrimPrefix(current) == "" {
		return true
	}
	return Compare(tag, current) > 0
}

// canonical converts the input into the form x/mod/semver expects: a single
// leading "v". Inputs already in that form pass through unchanged.
func canonical(s string) string {
	s = TrimPrefix(s)
	if s == "" {
		return ""
	}
	return "v" + s
}
