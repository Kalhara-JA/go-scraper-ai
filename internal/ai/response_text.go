package ai

import (
	"fmt"
	"strings"

	genai "google.golang.org/genai"
)

// textFromResponse is shared by planner and extractor.
func textFromResponse(resp *genai.GenerateContentResponse) (string, error) {
	if resp == nil {
		return "", fmt.Errorf("gemini returned no candidates")
	}
	out := strings.TrimSpace(resp.Text())
	if out == "" {
		return "", fmt.Errorf("gemini returned empty text")
	}
	return out, nil
}
