package protocol

import (
	"fmt"
	"strconv"
	"strings"
)

// SemVer represents a parsed semantic version (major.minor.patch[-prerelease]).
type SemVer struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
}

// ParseVersion parses a semantic version string with an optional leading "v".
func ParseVersion(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return SemVer{}, fmt.Errorf("sürüm boş")
	}
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx]
	}
	var pre string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		pre = s[idx+1:]
		s = s[:idx]
		if pre == "" {
			return SemVer{}, fmt.Errorf("geçersiz ön sürüm: %q", raw)
		}
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return SemVer{}, fmt.Errorf("geçersiz sürüm biçimi: %q", raw)
	}
	nums := make([]int, 3)
	for i, part := range parts {
		if part == "" || (len(part) > 1 && part[0] == '0') {
			return SemVer{}, fmt.Errorf("geçersiz sürüm sayısı: %q", raw)
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return SemVer{}, fmt.Errorf("geçersiz sürüm sayısı: %q", raw)
		}
		nums[i] = n
	}
	return SemVer{Major: nums[0], Minor: nums[1], Patch: nums[2], Prerelease: pre}, nil
}

// Compare compares two semantic versions (-1 if a < b, 0 if equal, +1 if a > b).
func (a SemVer) Compare(b SemVer) int {
	switch {
	case a.Major != b.Major:
		return cmpInt(a.Major, b.Major)
	case a.Minor != b.Minor:
		return cmpInt(a.Minor, b.Minor)
	case a.Patch != b.Patch:
		return cmpInt(a.Patch, b.Patch)
	case a.Prerelease == b.Prerelease:
		return 0
	case a.Prerelease == "":
		return 1
	case b.Prerelease == "":
		return -1
	default:
		if a.Prerelease < b.Prerelease {
			return -1
		}
		return 1
	}
}

// CompareVersion parses and compares two version strings.
func CompareVersion(a, b string) (int, error) {
	va, err := ParseVersion(a)
	if err != nil {
		return 0, err
	}
	vb, err := ParseVersion(b)
	if err != nil {
		return 0, err
	}
	return va.Compare(vb), nil
}

// IsBelowVersion reports whether current is a valid SemVer strictly below threshold,
// or unknown/unparseable when threshold is valid (excluding "dev" local builds).
func IsBelowVersion(current, threshold string) bool {
	minVer, err := ParseVersion(threshold)
	if err != nil {
		return false
	}
	trimmed := strings.TrimSpace(current)
	if strings.EqualFold(trimmed, "dev") {
		return false
	}
	curVer, err := ParseVersion(trimmed)
	if err != nil {
		return true
	}
	return curVer.Compare(minVer) < 0
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	return 1
}
