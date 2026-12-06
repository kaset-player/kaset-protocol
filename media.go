package protocol

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

var videoID = regexp.MustCompile("^[A-Za-z0-9_-]{11}$")

// ExternalTrack builds a queue entry from a user-supplied web URL.
func ExternalTrack(input string) (Track, error) {
	if len(input) > 2048 || strings.ContainsFunc(input, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\\'
	}) {
		return Track{}, fmt.Errorf("harici bağlantı geçersiz")
	}
	u, err := url.Parse(input)
	if err != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return Track{}, fmt.Errorf("harici bağlantı HTTP veya HTTPS olmalı")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if len(host) > 253 || !strings.Contains(host, ".") || net.ParseIP(host) != nil ||
		strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".home.arpa") {
		return Track{}, fmt.Errorf("harici bağlantıda herkese açık bir alan adı kullan")
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.Trim(label, "-") != label ||
			strings.ContainsFunc(label, func(r rune) bool {
				return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
			}) {
			return Track{}, fmt.Errorf("harici bağlantının alan adı geçersiz")
		}
	}
	last := host[strings.LastIndexByte(host, '.')+1:]
	if last[0] < 'a' || last[0] > 'z' {
		return Track{}, fmt.Errorf("harici bağlantının alan adı geçersiz")
	}
	if port := u.Port(); port != "" && !(port == "80" && u.Scheme == "http") && !(port == "443" && u.Scheme == "https") {
		return Track{}, fmt.Errorf("harici bağlantı standart HTTP veya HTTPS portunu kullanmalı")
	}
	sum := sha256.Sum256([]byte(input))
	return Track{Video: fmt.Sprintf("web-%x", sum[:16]), Source: input, Title: "Harici medya · " + host}, nil
}

// ValidMedia reports whether a video ID matches its optional external source.
func ValidMedia(video, source string) bool {
	if source == "" {
		return videoID.MatchString(video)
	}
	track, err := ExternalTrack(source)
	return err == nil && video == track.Video
}
