package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type GeminiProvider struct {
	apiKey     string
	httpClient http.Client
}

func NewGeminiProvider(apiKey string) *GeminiProvider {
	return &GeminiProvider{
		apiKey: apiKey,
		httpClient: http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// req/res shape
type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	UsageMetadata struct {
		TotalTokenCount int `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

func (g *GeminiProvider) GenerateRCA(ctx context.Context, req RCARequest) (*RCAResponse, error) {
	prompt := buildPrompt(req)
	body := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: prompt}}},
		},
	}

	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1/models/gemini-2.5-flash:generateContent?key=%s",
		g.apiKey,
	)

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))

	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini API error %d: %s", resp.StatusCode, string(respBytes))
	}

	var geminiResp geminiResponse
	if err := json.Unmarshal(respBytes, &geminiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 {
		return nil, fmt.Errorf("no response from gemini")
	}

	// parse structed response from gmeini
	rawText := geminiResp.Candidates[0].Content.Parts[0].Text
	rootCause, fix := parseGeminiResponse(rawText)

	return &RCAResponse{
		RootCause:      rootCause,
		RecommendedFix: fix,
		Confidence:     "high",
		TokensUsed:     geminiResp.UsageMetadata.TotalTokenCount,
		ModelVersion:   "gemini-1.5-flash",
	}, nil
}

// simple parser to split the response into root cause and recommended fix based on the expected format
func buildPrompt(req RCARequest) string {
	payloadStr, _ := json.MarshalIndent(req.Payload, "", "  ")

	return fmt.Sprintf(`You are an expert Site Reliability Engineer analyzing a production incident.

An alert has fired with the following details:
- Service: %s
- Alert Type: %s
- Severity: %s
- Region: %s
- Alert Payload: %s

Provide a concise root cause analysis in exactly this format:

ROOT_CAUSE:
[2-3 sentences explaining the most likely root cause based on the alert type and payload]

RECOMMENDED_FIX:
[Numbered list of 3-5 specific actionable steps to resolve this issue, ordered by priority]

Be specific, technical, and actionable. Focus on what an on-call engineer needs to do right now.`,
		req.ServiceName,
		req.AlertType,
		req.Severity,
		req.Region,
		string(payloadStr),
	)
}

func parseGeminiResponse(raw string) (rootCause, fix string) {
	rootCauseIdx := indexOf(raw, "ROOT_CAUSE:")
	fixIdx := indexOf(raw, "RECOMMENDED_FIX:")

	if rootCauseIdx == -1 || fixIdx == -1 {
		// If Gemini didn't follow the format, return the whole response as root cause
		return raw, "See root cause analysis above for remediation steps."
	}

	rootCause = trim(raw[rootCauseIdx+len("ROOT_CAUSE:") : fixIdx])
	fix = trim(raw[fixIdx+len("RECOMMENDED_FIX:"):])
	return rootCause, fix
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func trim(s string) string {
	// Remove leading/trailing whitespace and newlines
	result := []byte(s)
	start := 0
	for start < len(result) && (result[start] == ' ' || result[start] == '\n' || result[start] == '\r') {
		start++
	}
	end := len(result)
	for end > start && (result[end-1] == ' ' || result[end-1] == '\n' || result[end-1] == '\r') {
		end--
	}
	return string(result[start:end])
}
