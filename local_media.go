package protocol

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

const (
	localKind          = "local"
	localVideoPrefix   = "local-"
	maxLocalTitleRunes = 200
	maxLocalFieldRunes = 160
	maxLocalDurationMS = 7 * 24 * 3600 * 1000
)

// LocalTrack validates a path-free local media descriptor and builds a Track.
func LocalTrack(desc LocalDescriptor) (Track, error) {
	cleaned, err := sanitizeLocalDescriptor(desc)
	if err != nil {
		return Track{}, err
	}
	id := localDescriptorID(cleaned)
	return Track{
		Video:    id,
		Local:    &cleaned,
		Title:    cleaned.Title,
		Artist:   cleaned.Artist,
		Album:    cleaned.Album,
		Duration: float64(cleaned.DurationMS) / 1000,
	}, nil
}

// ValidateLocalDescriptor verifies that desc is safe, path-free, and within size limits.
func ValidateLocalDescriptor(desc *LocalDescriptor) error {
	if desc == nil {
		return errors.New("yerel medya tanıtıcısı boş")
	}
	_, err := sanitizeLocalDescriptor(*desc)
	return err
}

// ValidTrackMedia reports whether track has a valid YouTube, external, or local identity.
func ValidTrackMedia(track Track) bool {
	if track.Local != nil {
		if track.Source != "" {
			return false
		}
		built, err := LocalTrack(*track.Local)
		return err == nil && track.Video == built.Video
	}
	return ValidMedia(track.Video, track.Source)
}

func sanitizeLocalDescriptor(desc LocalDescriptor) (LocalDescriptor, error) {
	kind := strings.TrimSpace(desc.Kind)
	if kind == "" {
		kind = localKind
	}
	if kind != localKind {
		return LocalDescriptor{}, errors.New("yerel medya türü geçersiz")
	}
	title, err := cleanLocalField(desc.Title, maxLocalTitleRunes, true)
	if err != nil {
		return LocalDescriptor{}, fmt.Errorf("yerel medya başlığı geçersiz: %w", err)
	}
	artist, err := cleanLocalField(desc.Artist, maxLocalFieldRunes, false)
	if err != nil {
		return LocalDescriptor{}, fmt.Errorf("yerel medya sanatçısı geçersiz: %w", err)
	}
	album, err := cleanLocalField(desc.Album, maxLocalFieldRunes, false)
	if err != nil {
		return LocalDescriptor{}, fmt.Errorf("yerel medya albümü geçersiz: %w", err)
	}
	if desc.DurationMS < 0 || desc.DurationMS > maxLocalDurationMS {
		return LocalDescriptor{}, errors.New("yerel medya süresi geçersiz")
	}
	if desc.Size < 0 {
		return LocalDescriptor{}, errors.New("yerel medya boyutu geçersiz")
	}
	hash := strings.ToLower(strings.TrimSpace(desc.SHA256))
	if hash != "" && !validSHA256Hex(hash) {
		return LocalDescriptor{}, errors.New("yerel medya SHA-256 özeti geçersiz")
	}
	out := LocalDescriptor{
		Kind:       localKind,
		Title:      title,
		Artist:     artist,
		Album:      album,
		DurationMS: desc.DurationMS,
		Size:       desc.Size,
		SHA256:     hash,
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return LocalDescriptor{}, err
	}
	if len(raw) > MaxLocalDescriptorBytes {
		return LocalDescriptor{}, fmt.Errorf("yerel medya tanıtıcısı %d bayt sınırını aşıyor", MaxLocalDescriptorBytes)
	}
	return out, nil
}

func cleanLocalField(s string, maxRunes int, required bool) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		if required {
			return "", errors.New("boş olamaz")
		}
		return "", nil
	}
	if strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}) {
		return "", errors.New("kontrol karakteri içeremez")
	}
	runes := []rune(s)
	if len(runes) > maxRunes {
		s = string(runes[:maxRunes])
	}
	return s, nil
}

func validSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func localDescriptorID(desc LocalDescriptor) string {
	var seed string
	if desc.SHA256 != "" {
		seed = "sha256:" + desc.SHA256
	} else {
		seed = fmt.Sprintf("meta:%s|%s|%s|%d|%d",
			strings.ToLower(desc.Title),
			strings.ToLower(desc.Artist),
			strings.ToLower(desc.Album),
			desc.DurationMS,
			desc.Size,
		)
	}
	sum := sha256.Sum256([]byte(seed))
	return localVideoPrefix + hex.EncodeToString(sum[:8])
}
