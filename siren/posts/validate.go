package posts

import "strconv"

type PlatformLimits struct {
	MaxContent int
	MaxImage   int
	MaxVideo   int
}

var platformLimits = map[string]PlatformLimits{
	"twitter":   {MaxContent: 280, MaxImage: 4, MaxVideo: 1},
	"linkedin":  {MaxContent: 3000, MaxImage: 20, MaxVideo: 1},
	"instagram": {MaxContent: 2200, MaxImage: 10, MaxVideo: 1},
	"facebook":  {MaxContent: 63206, MaxImage: 10, MaxVideo: 1},
	"tiktok":    {MaxContent: 2200, MaxImage: 0, MaxVideo: 1},
	"youtube":   {MaxContent: 5000, MaxImage: 1, MaxVideo: 1},
}

func ValidatePost(content string, provider string, imageCount int) []string {
	var errors []string

	limits, ok := platformLimits[provider]
	if !ok {
		errors = append(errors, "unknown platform provider: "+provider)
		return errors
	}

	if len(content) > limits.MaxContent {
		errors = append(errors, "content exceeds maximum length of "+strconv.Itoa(limits.MaxContent)+" characters for "+provider)
	}

	if imageCount > limits.MaxImage {
		errors = append(errors, "too many images for "+provider+": maximum is "+strconv.Itoa(limits.MaxImage))
	}

	return errors
}
