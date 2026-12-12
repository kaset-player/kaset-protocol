// Package protocol defines the HTTP and JSON contract for Kaset rooms.
package protocol

import "time"

const (
	// Endpoint is the versioned room HTTP path.
	Endpoint = "/room/v1"
	// LobbyEndpoint is the public room directory path.
	LobbyEndpoint = "/rooms/v1"
	// ExternalMediaHeader advertises support for external queue entries.
	ExternalMediaHeader = "X-Kaset-External-Media"
	// LocalMediaHeader advertises support for Syncplay-style local media descriptors.
	LocalMediaHeader = "X-Kaset-Local-Media"
	// ReadyGateHeader advertises support for ready-gate synchronized starts.
	ReadyGateHeader = "X-Kaset-Ready-Gate"
	// ClientVersionHeader carries the client's embedded SemVer version.
	ClientVersionHeader = "X-Kaset-Client"
	// ReservedSystemUsername is reserved for server-originated room notices.
	ReservedSystemUsername = "Sunucu"
	// ChatVersion identifies the supported room chat protocol.
	ChatVersion = 2
	// QueueLimit is the maximum number of tracks in a room queue or batch.
	QueueLimit = 200
	// MaxLocalDescriptorBytes caps the serialized JSON size of one local descriptor.
	MaxLocalDescriptorBytes = 1024
)

// LocalDescriptor describes a path-free local audio track shared in a room.
type LocalDescriptor struct {
	Kind       string `json:"kind"`
	Title      string `json:"title"`
	Artist     string `json:"artist,omitempty"`
	Album      string `json:"album,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	Size       int64  `json:"size,omitempty"`
	SHA256     string `json:"sha256,omitempty"`
}

// Track describes one playable queue entry.
type Track struct {
	EntryID   string           `json:"entry_id,omitempty"`
	Video     string           `json:"video"`
	Source    string           `json:"source,omitempty"`
	Local     *LocalDescriptor `json:"local,omitempty"`
	Artist    string           `json:"artist,omitempty"`
	Album     string           `json:"album,omitempty"`
	Title     string           `json:"title,omitempty"`
	Duration  float64          `json:"duration,omitempty"`
	Thumbnail string           `json:"thumbnail_url,omitempty"`
}

// Gate reports how many capable members are ready before playback starts.
type Gate struct {
	Ready     int     `json:"ready"`
	Total     int     `json:"total"`
	ExpiresIn float64 `json:"expires_in"`
}

// State is a snapshot of the server's playback timeline.
type State struct {
	ChatVersion     int              `json:"chat_version,omitempty"`
	Chat            []ChatMessage    `json:"chat,omitempty"`
	PreviousVideo   string           `json:"previous_video,omitempty"`
	TrackSequence   uint64           `json:"track_sequence,omitempty"`
	StartsIn        float64          `json:"starts_in,omitempty"`
	ReadyGate       bool             `json:"ready_gate,omitempty"`
	Gate            *Gate            `json:"gate,omitempty"`
	InsertSupported bool             `json:"insert_supported,omitempty"`
	Members         []Member         `json:"members,omitempty"`
	Video           string           `json:"video"`
	Source          string           `json:"source,omitempty"`
	Local           *LocalDescriptor `json:"local,omitempty"`
	ExternalMedia   bool             `json:"external_media,omitempty"`
	LocalMedia      bool             `json:"local_media,omitempty"`
	Position        float64          `json:"position"`
	Paused          bool             `json:"paused"`
	Title           string           `json:"title,omitempty"`
	Duration        float64          `json:"duration,omitempty"`
	Queue           []Track          `json:"queue,omitempty"`
	Owner           bool             `json:"owner,omitempty"`
	CanControl      bool             `json:"can_control,omitempty"`
	CanAppend       bool             `json:"can_append,omitempty"`
	Stopped         bool             `json:"stopped,omitempty"`
	HasPrevious     bool             `json:"has_previous,omitempty"`
	Artist          string           `json:"artist,omitempty"`
	Album           string           `json:"album,omitempty"`
	QueueSupported  bool             `json:"queue_supported,omitempty"`
	ServerVersion   string           `json:"server_version,omitempty"`
	Revision        uint64           `json:"revision"`
}

// SupportsChat reports whether the server speaks the supported chat protocol.
func (s State) SupportsChat() bool { return s.ChatVersion == ChatVersion }

// Command changes the timeline. Seek positions are absolute seconds.
type Command struct {
	Text     string   `json:"text,omitempty"`
	EntryID  string   `json:"entry_id,omitempty"`
	MemberID string   `json:"member_id,omitempty"`
	Action   string   `json:"action"`
	Video    string   `json:"video,omitempty"`
	Sequence uint64   `json:"sequence,omitempty"`
	Tracks   []Track  `json:"tracks,omitempty"`
	Position *float64 `json:"position,omitempty"`
}

// Listing describes an available room without exposing credentials.
type Listing struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Locked           bool   `json:"locked"`
	Everyone         bool   `json:"everyone"`
	EveryoneControls bool   `json:"everyone_controls"`
	Members          int    `json:"members"`
}

// CreateRoom describes a new room and its queue permissions.
type CreateRoom struct {
	ClientID         string `json:"client_id"`
	Username         string `json:"username"`
	Name             string `json:"name"`
	Password         string `json:"password,omitempty"`
	CreationKey      string `json:"creation_key,omitempty"`
	Everyone         bool   `json:"everyone"`
	EveryoneControls bool   `json:"everyone_controls"`
}

// Member is a display identity without its authentication credential.
type Member struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Owner    bool   `json:"owner,omitempty"`
}

// ChatMessage is an authenticated message in room order.
type ChatMessage struct {
	ID       uint64    `json:"id"`
	Username string    `json:"username"`
	SentAt   time.Time `json:"sent_at"`
	Text     string    `json:"text"`
	System   bool      `json:"system,omitempty"`
}
