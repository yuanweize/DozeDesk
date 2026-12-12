package dozedesk

// PlayerInfo contains no file paths, titles, credentials or arbitrary metadata.
type PlayerInfo struct {
	Kind           string   `json:"kind"`
	Paused         *bool    `json:"paused,omitempty"`
	Position       *float64 `json:"position,omitempty"`
	Duration       *float64 `json:"duration,omitempty"`
	Seekable       bool     `json:"seekable"`
	AudioTracks    int      `json:"audio_tracks"`
	SubtitleTracks int      `json:"subtitle_tracks"`
}
