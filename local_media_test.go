package protocol

import (
	"strings"
	"testing"
)

func TestLocalTrackValidationAndSizeLimit(t *testing.T) {
	validHash := strings.Repeat("a", 64)
	track, err := LocalTrack(LocalDescriptor{
		Kind:       "local",
		Title:      "Deneme Parça",
		Artist:     "Sanatçı",
		Album:      "Albüm",
		DurationMS: 215000,
		Size:       8421337,
		SHA256:     validHash,
	})
	if err != nil {
		t.Fatalf("LocalTrack: %v", err)
	}
	if !strings.HasPrefix(track.Video, "local-") || track.Local == nil {
		t.Fatalf("unexpected local track: %+v", track)
	}
	if !ValidTrackMedia(track) {
		t.Fatalf("expected ValidTrackMedia true for %+v", track)
	}

	// Without SHA256 also works.
	noHash, err := LocalTrack(LocalDescriptor{Title: "Sadece Başlık", DurationMS: 120000})
	if err != nil || !ValidTrackMedia(noHash) {
		t.Fatalf("LocalTrack without hash: %+v err=%v", noHash, err)
	}

	// Invalid hash rejected.
	if _, err := LocalTrack(LocalDescriptor{Title: "Bad", SHA256: "not-a-hash"}); err == nil {
		t.Fatal("expected invalid SHA256 to be rejected")
	}

	// Control characters rejected.
	if _, err := LocalTrack(LocalDescriptor{Title: "Bad\x1b[31mTitle"}); err == nil {
		t.Fatal("expected control chars to be rejected")
	}

	// Oversized descriptor (> 1024 bytes) rejected.
	huge := strings.Repeat("ü", 200) // multi-byte UTF-8 runes * 3 fields > 1024 bytes
	if _, err := LocalTrack(LocalDescriptor{
		Title:  huge,
		Artist: huge,
		Album:  huge,
		SHA256: validHash,
	}); err == nil {
		t.Fatal("expected > 1 KiB descriptor to be rejected")
	}

	// Hybrid Source + Local must be rejected by ValidTrackMedia.
	hybrid := track
	hybrid.Source = "https://example.com/a.mp3"
	if ValidTrackMedia(hybrid) {
		t.Fatal("hybrid external+local track must be rejected")
	}
}
