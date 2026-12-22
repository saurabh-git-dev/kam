package githubreleases

import (
	"strconv"
	"strings"
)

type version struct {
	core [3]int
	pre  []string
}

// Newer says whether latest is a newer version than running, both semantic versions with or without a leading v.
// comparable is false when either is not a version, such as "dev". A pre-release is never newer for a stable server.
func Newer(running, latest string) (newer, comparable bool) {
	r, ok := parse(running)
	l, ok2 := parse(latest)
	if !ok || !ok2 {
		return false, false
	}
	if len(l.pre) > 0 && len(r.pre) == 0 {
		return false, true
	}
	return compare(l, r) > 0, true
}

func parse(text string) (version, bool) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "v")
	text, _, _ = strings.Cut(text, "+")
	text, pre, hasPre := strings.Cut(text, "-")
	parts := strings.Split(text, ".")
	if len(parts) != 3 {
		return version{}, false
	}
	var v version
	for i, part := range parts {
		n, ok := number(part)
		if !ok {
			return version{}, false
		}
		v.core[i] = n
	}
	if hasPre {
		v.pre = strings.Split(pre, ".")
		for _, one := range v.pre {
			if one == "" {
				return version{}, false
			}
		}
	}
	return v, true
}

// number reads a numeric part, which semantic versioning writes without leading zeros.
func number(part string) (int, bool) {
	if !digits(part) || len(part) > 1 && part[0] == '0' {
		return 0, false
	}
	n, err := strconv.Atoi(part)
	return n, err == nil
}

func digits(part string) bool {
	return part != "" && strings.Trim(part, "0123456789") == ""
}

// compare orders versions by semantic versioning's precedence.
func compare(a, b version) int {
	for i := range a.core {
		if a.core[i] != b.core[i] {
			return sign(a.core[i] - b.core[i])
		}
	}
	switch {
	case len(a.pre) == 0 && len(b.pre) == 0:
		return 0
	case len(a.pre) == 0:
		return 1
	case len(b.pre) == 0:
		return -1
	}
	for i := 0; i < len(a.pre) && i < len(b.pre); i++ {
		if c := comparePart(a.pre[i], b.pre[i]); c != 0 {
			return c
		}
	}
	return sign(len(a.pre) - len(b.pre))
}

func comparePart(a, b string) int {
	// Numeric identifiers come before others.
	switch {
	case digits(a) && digits(b):
		x, _ := strconv.Atoi(a)
		y, _ := strconv.Atoi(b)
		return sign(x - y)
	case digits(a):
		return -1
	case digits(b):
		return 1
	}
	return strings.Compare(a, b)
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}

// IsVersion says whether text is a semantic version, with or without a leading v.
func IsVersion(text string) bool {
	_, ok := parse(text)
	return ok
}
