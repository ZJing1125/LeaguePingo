// Package releaseversion orders the versions used by both delivery paths.
package releaseversion

import (
	"strconv"
	"strings"
)

type version struct {
	parts [3]uint64
	pre   []string
}

func parse(raw string) *version {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "v")
	pieces := strings.SplitN(raw, "+", 2)
	core := strings.SplitN(pieces[0], "-", 2)
	numbers := strings.Split(core[0], ".")
	if len(numbers) != 3 {
		return nil
	}
	v := &version{}
	for i, value := range numbers {
		if value == "" || len(value) > 1 && value[0] == '0' {
			return nil
		}
		n, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return nil
		}
		v.parts[i] = n
	}
	if len(core) == 2 {
		if core[1] == "" {
			return nil
		}
		v.pre = strings.Split(core[1], ".")
		for _, value := range v.pre {
			if value == "" {
				return nil
			}
			for _, r := range value {
				if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '-') {
					return nil
				}
			}
			if len(value) > 1 && value[0] == '0' {
				if _, err := strconv.ParseUint(value, 10, 64); err == nil {
					return nil
				}
			}
		}
	}
	return v
}

func Newer(candidate, current string) bool {
	a, b := parse(candidate), parse(current)
	if a == nil || b == nil {
		return false
	}
	for i := range a.parts {
		if a.parts[i] != b.parts[i] {
			return a.parts[i] > b.parts[i]
		}
	}
	if len(a.pre) == 0 || len(b.pre) == 0 {
		return len(a.pre) == 0 && len(b.pre) > 0
	}
	for i := 0; i < max(len(a.pre), len(b.pre)); i++ {
		if i >= len(a.pre) || i >= len(b.pre) {
			return i >= len(b.pre)
		}
		if a.pre[i] == b.pre[i] {
			continue
		}
		an, ae := strconv.ParseUint(a.pre[i], 10, 64)
		bn, be := strconv.ParseUint(b.pre[i], 10, 64)
		switch {
		case ae == nil && be == nil:
			return an > bn
		case ae == nil:
			return false
		case be == nil:
			return true
		default:
			return a.pre[i] > b.pre[i]
		}
	}
	return false
}

func Valid(raw string) bool { return parse(raw) != nil }
