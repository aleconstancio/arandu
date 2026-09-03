package video

import (
	"context"
	"fmt"
	"time"

	"github.com/aleconstancio/arandu/v2/engine/core/gateway"
)

// ToolInput extends VideoRequest with tool-specific fields.
type ToolInput struct {
	VideoSubject     string  `json:"video_subject" description:"The subject or topic of the video to generate"`
	VideoAspect      string  `json:"video_aspect,omitempty" description:"Aspect ratio (e.g. 9:16, 16:9)"`
	VoiceName        string  `json:"voice_name,omitempty" description:"Voice name for narration"`
	VoiceVolume      float64 `json:"voice_volume,omitempty" description:"Voice volume (0.0-1.0)"`
	BGMType          string  `json:"bgm_type,omitempty" description:"Background music type"`
	BGMVolume        float64 `json:"bgm_volume,omitempty" description:"BGM volume (0.0-1.0)"`
	SubtitleEnabled  bool    `json:"subtitle_enabled,omitempty" description:"Enable subtitles"`
	SubtitlePosition string  `json:"subtitle_position,omitempty" description:"Subtitle position on screen"`
	VideoSource      string  `json:"video_source,omitempty" description:"Source for video material"`
	VideoMaterials   string  `json:"video_materials,omitempty" description:"Custom video materials (JSON array)"`
	VideoCount       int     `json:"video_count,omitempty" description:"Number of videos to generate"`
	VideoDuration    string  `json:"video_duration,omitempty" description:"Target video duration"`
	Timeout          int     `json:"timeout,omitempty" description:"Max seconds to wait for completion (default 300)"`
}

// ToVideoRequest converts ToolInput to VideoRequest.
func (t ToolInput) ToVideoRequest() VideoRequest {
	return VideoRequest{
		VideoSubject:     t.VideoSubject,
		VideoAspect:      t.VideoAspect,
		VoiceName:        t.VoiceName,
		VoiceVolume:      t.VoiceVolume,
		BGMType:          t.BGMType,
		BGMVolume:        t.BGMVolume,
		SubtitleEnabled:  t.SubtitleEnabled,
		SubtitlePosition: t.SubtitlePosition,
		VideoSource:      t.VideoSource,
		VideoMaterials:   t.VideoMaterials,
		VideoCount:       t.VideoCount,
		VideoDuration:    t.VideoDuration,
	}
}

// SyncResult is the result of a synchronous video generation call.
type SyncResult struct {
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	VideoURL string `json:"video_url"`
}

// AsyncResult is the result of an async video generation call.
type AsyncResult struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

// NewVideoGenerationTool creates a synchronous video generation tool.
// It creates the task and waits for completion, returning the video URL.
func NewVideoGenerationTool(client *Client) *gateway.FuncTool[ToolInput] {
	return gateway.NewFuncTool[ToolInput](
		"video_generation",
		"Generate a video by subject/topic. Creates a video task, waits for completion, and returns the final video URL.",
		func(ctx context.Context, input ToolInput) (any, error) {
			req := input.ToVideoRequest()

			resp, err := client.CreateTask(ctx, req)
			if err != nil {
				return nil, fmt.Errorf("create task: %w", err)
			}

			timeout := time.Duration(input.Timeout) * time.Second
			if timeout <= 0 {
				timeout = 300 * time.Second
			}

			result, err := client.WaitForCompletion(ctx, resp.TaskID, timeout)
			if err != nil {
				return nil, fmt.Errorf("wait for completion: %w", err)
			}

			return SyncResult{
				TaskID:   result.TaskID,
				Status:   result.Status,
				VideoURL: result.VideoURL,
			}, nil
		},
	)
}

// NewVideoGenerationAsyncTool creates an async video generation tool.
// It creates the task and returns the task_id immediately without waiting.
func NewVideoGenerationAsyncTool(client *Client) *gateway.FuncTool[ToolInput] {
	return gateway.NewFuncTool[ToolInput](
		"video_generation_async",
		"Start a video generation task and return the task_id immediately. Use video_task_status to check completion.",
		func(ctx context.Context, input ToolInput) (any, error) {
			req := input.ToVideoRequest()

			resp, err := client.CreateTask(ctx, req)
			if err != nil {
				return nil, fmt.Errorf("create task: %w", err)
			}

			return AsyncResult{
				TaskID: resp.TaskID,
				Status: resp.Status,
			}, nil
		},
	)
}

// TaskStatusInput is the input for checking task status.
type TaskStatusInput struct {
	TaskID string `json:"task_id" description:"The task ID to check"`
}

// NewVideoTaskStatusTool creates a tool to check video task status.
func NewVideoTaskStatusTool(client *Client) *gateway.FuncTool[TaskStatusInput] {
	return gateway.NewFuncTool[TaskStatusInput](
		"video_task_status",
		"Check the status of a video generation task. Returns status and video URL if completed.",
		func(ctx context.Context, input TaskStatusInput) (any, error) {
			result, err := client.GetTask(ctx, input.TaskID)
			if err != nil {
				return nil, fmt.Errorf("get task: %w", err)
			}

			return SyncResult{
				TaskID:   result.TaskID,
				Status:   result.Status,
				VideoURL: result.VideoURL,
			}, nil
		},
	)
}
