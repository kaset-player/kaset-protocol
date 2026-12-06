package protocol

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"unicode"
)

const (
	// ChatHistoryLimit is the maximum number of messages in a room snapshot.
	ChatHistoryLimit = 50
	// ChatTextLimit is the maximum number of runes per chat message.
	ChatTextLimit = 500
)

// CleanChatText strips terminal escape sequences and control characters.
func CleanChatText(text string) string {
	// Translate UTF-8 C1 controls to their seven-bit escape equivalents.
	var input strings.Builder
	for _, r := range text {
		if r >= 0x80 && r <= 0x9f {
			input.WriteByte(0x1b)
			input.WriteByte(byte(r - 0x40))
		} else {
			input.WriteRune(r)
		}
	}
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Zl, unicode.Zp) ||
			(unicode.Is(unicode.Cf, r) && r != '\u200d' && r != '\u200c') {
			return -1
		}
		return r
	}, ansi.Strip(input.String())))
}
