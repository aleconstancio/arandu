// Package video provides a type-safe HTTP client for MoneyPrinterTurbo's video generation API.
package video

// VideoRequest is the request body for POST /api/v1/video.
type VideoRequest struct {
	VideoSubject     string  `json:"video_subject"`
	VideoAspect      string  `json:"video_aspect,omitempty"`
	VoiceName        string  `json:"voice_name,omitempty"`
	VoiceVolume      float64 `json:"voice_volume,omitempty"`
	BGMType          string  `json:"bgm_type,omitempty"`
	BGMVolume        float64 `json:"bgm_volume,omitempty"`
	SubtitleEnabled  bool    `json:"subtitle_enabled,omitempty"`
	SubtitlePosition string  `json:"subtitle_position,omitempty"`
	VideoSource      string  `json:"video_source,omitempty"`
	VideoMaterials   string  `json:"video_materials,omitempty"`
	VideoCount       int     `json:"video_count,omitempty"`
	VideoDuration    string  `json:"video_duration,omitempty"`
	MaxConcurrent    int     `json:"max_concurrent_tasks,omitempty"`
}

// VideoResponse is the response from the video task endpoints.
type VideoResponse struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	VideoURL string `json:"video_url,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ProgressEvent is a single SSE event from the progress stream.
type ProgressEvent struct {
	Stage    string  `json:"stage"`
	Progress float64 `json:"progress"`
	Message  string  `json:"message,omitempty"`
}
