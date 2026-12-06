package protocol

import (
	"strings"
	"testing"
)

func TestExternalTrackValidation(t *testing.T) {
	track, err := ExternalTrack("https://Example.COM/watch?v=1")
	if err != nil {
		t.Fatalf("ExternalTrack valid URL failed: %v", err)
	}
	if !strings.HasPrefix(track.Video, "web-") || track.Source != "https://Example.COM/watch?v=1" || track.Title != "Harici medya · example.com" {
		t.Fatalf("unexpected external track: %+v", track)
	}
	if !ValidMedia(track.Video, track.Source) || ValidMedia("web-0000", track.Source) {
		t.Fatal("external media ID validation did not match the source")
	}
	if !ValidMedia("aaaaaaaaaaa", "") || ValidMedia("web-0000", "") {
		t.Fatal("video ID validation failed")
	}

	invalid := []string{
		"",
		"file:///etc/passwd",
		"ftp://example.com/video.mp4",
		"https://user:pass@example.com/video",
		"https://127.0.0.1/video",
		"https://[::1]/video",
		"https://localhost/video",
		"https://media.local/video",
		"https://media.internal/video",
		"https://router.home.arpa/video",
		"https://example.com:8443/video",
		"http://example.com:443/video",
		"https://example.com/bad path",
		"https://example.com/bad\\path",
		"https://example.123/video",
	}
	for _, raw := range invalid {
		if _, err := ExternalTrack(raw); err == nil {
			t.Fatalf("ExternalTrack accepted invalid URL %q", raw)
		}
	}
}
