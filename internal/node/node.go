package node

import (
	"errors"
	"strings"
)

var ErrEmptyName = errors.New("node: empty name")

func Normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func Validate(name string) error {
	if name == "" {
		return ErrEmptyName
	}
	if strings.ContainsRune(name, '#') {
		return ErrInvalidChar
	}
	return nil
}

var ErrInvalidChar = errors.New("node: name contains reserved character '#'")

func NormalizeAll(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for _, n := range names {
		nn := Normalize(n)
		if nn == "" {
			continue
		}
		if _, ok := seen[nn]; ok {
			continue
		}
		seen[nn] = struct{}{}
		out = append(out, nn)
	}
	return out
}

func Sort(names []string) {
	for i := 1; i < len(names); i++ {
		key := names[i]
		j := i - 1
		for j >= 0 && names[j] > key {
			names[j+1] = names[j]
			j--
		}
		names[j+1] = key
	}
}

func Contains(names []string, target string) bool {
	for _, n := range names {
		if n == target {
			return true
		}
	}
	return false
}

func Diff(a, b []string) []string {
	set := make(map[string]struct{}, len(b))
	for _, x := range b {
		set[x] = struct{}{}
	}
	var result []string
	for _, x := range a {
		if _, ok := set[x]; !ok {
			result = append(result, x)
		}
	}
	return result
}
