package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const defaultGeminiModel = "gemini-3.5-flash-lite"

var (
	geminiAPIBaseURL    = "https://generativelanguage.googleapis.com/v1beta/models"
	geminiFallbackList  = []string{"gemini-3.5-flash-lite", "gemini-flash-lite-latest", "gemini-3.1-flash-lite"}
	geminiRetryBackoffs = []time.Duration{300 * time.Millisecond}
	apiKeyQueryRegex    = regexp.MustCompile(`([?&]key=)[^&\s"]+`)
)

// AIError menandai kesalahan layanan AI dengan kategori agar pesan ke guru ramah non-IT.
type AIError struct {
	Kind       string // config, quota, busy, timeout, network, empty, unknown
	HTTPStatus int
	Detail     string
}

func (e *AIError) Error() string {
	return e.Detail
}

func redactKeyInText(s string, apiKey string) string {
	cleaned := apiKeyQueryRegex.ReplaceAllString(s, "${1}[REDACTED]")
	if apiKey != "" {
		cleaned = strings.ReplaceAll(cleaned, apiKey, "[REDACTED]")
	}
	return cleaned
}

func isDeprecatedGeminiModel(model string) bool {
	switch strings.ToLower(strings.TrimSpace(model)) {
	case "gemini-1.5-flash", "gemini-1.5-pro", "gemini-2.0-flash", "gemini-2.0-flash-lite", "gemini-2.5-flash":
		return true
	default:
		return false
	}
}

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []struct {
		FinishReason string `json:"finishReason"`
		Content      struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// Fallback API Keys (hanya dari env)
var fallbackAPIKeys = []string{}

// resolveGeminiModels menentukan urutan model Gemini cepat & tersedia, sekaligus melewati model usang.
func resolveGeminiModels(envModel string) []string {
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(envModel), "models/"))
	seen := make(map[string]bool)
	var list []string
	add := func(m string) {
		if m != "" && !seen[m] {
			seen[m] = true
			list = append(list, m)
		}
	}

	if cleaned != "" && !isDeprecatedGeminiModel(cleaned) {
		add(cleaned)
	}
	for _, m := range geminiFallbackList {
		add(m)
	}
	return list
}

func classifyGeminiHTTPStatus(status int, body string) string {
	switch status {
	case http.StatusTooManyRequests:
		return "quota"
	case http.StatusServiceUnavailable, http.StatusBadGateway, http.StatusGatewayTimeout:
		return "busy"
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusBadRequest:
		if strings.Contains(strings.ToLower(body), "quota") {
			return "quota"
		}
		return "config"
	default:
		if status >= 500 {
			return "busy"
		}
		return "unknown"
	}
}

func isTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded")
}

func callGeminiModel(client *http.Client, model, apiKey string, jsonData []byte) (string, int, *AIError) {
	url := fmt.Sprintf("%s/%s:generateContent?key=%s", strings.TrimRight(geminiAPIBaseURL, "/"), model, apiKey)
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		kind := "network"
		if isTimeoutError(err) {
			kind = "timeout"
		}
		return "", 0, &AIError{
			Kind:       kind,
			HTTPStatus: 0,
			Detail:     redactKeyInText(err.Error(), apiKey),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		bodyStr := redactKeyInText(string(body), apiKey)
		return "", resp.StatusCode, &AIError{
			Kind:       classifyGeminiHTTPStatus(resp.StatusCode, bodyStr),
			HTTPStatus: resp.StatusCode,
			Detail:     fmt.Sprintf("model %s HTTP %d: %s", model, resp.StatusCode, bodyStr),
		}
	}

	var result GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", resp.StatusCode, &AIError{
			Kind:       "unknown",
			HTTPStatus: resp.StatusCode,
			Detail:     fmt.Sprintf("decode failed: %v", err),
		}
	}

	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		txt := strings.TrimSpace(result.Candidates[0].Content.Parts[0].Text)
		if txt != "" {
			return txt, resp.StatusCode, nil
		}
	}
	return "", resp.StatusCode, &AIError{
		Kind:       "empty",
		HTTPStatus: resp.StatusCode,
		Detail:     fmt.Sprintf("model %s returned empty candidate", model),
	}
}

func collectGeminiAPIKeys() []string {
	var rawKeys []string
	for _, envName := range []string{"GEMINI_API_KEY", "GEMINI_API_KEY_1", "GEMINI_API_KEY_2", "GEMINI_API_KEY_3"} {
		if val := strings.TrimSpace(os.Getenv(envName)); val != "" {
			rawKeys = append(rawKeys, val)
		}
	}
	rawKeys = append(rawKeys, fallbackAPIKeys...)

	seen := make(map[string]bool, len(rawKeys))
	finalKeys := make([]string, 0, len(rawKeys))
	for _, k := range rawKeys {
		if k != "" && !seen[k] {
			seen[k] = true
			finalKeys = append(finalKeys, k)
		}
	}
	return finalKeys
}

// AskGemini mengirim prompt ke Gemini dengan timeout cepat, rotasi API key, dan fallback antar-model.
func AskGemini(prompt string) (string, error) {
	finalKeys := collectGeminiAPIKeys()
	if len(finalKeys) == 0 {
		return "", &AIError{
			Kind:   "config",
			Detail: "GEMINI_API_KEY tidak tersedia di environment",
		}
	}

	reqData := map[string]interface{}{
		"contents": []interface{}{
			map[string]interface{}{
				"parts": []interface{}{
					map[string]string{"text": prompt},
				},
			},
		},
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", &AIError{Kind: "unknown", Detail: err.Error()}
	}

	var lastErr *AIError
	client := &http.Client{Timeout: 8 * time.Second}
	models := resolveGeminiModels(os.Getenv("GEMINI_MODEL"))
	deadline := time.Now().Add(24 * time.Second)

	for _, model := range models {
		tryNextModel := false
		for _, apiKey := range finalKeys {
			for attempt := 0; attempt <= len(geminiRetryBackoffs); attempt++ {
				if time.Now().After(deadline) {
					break
				}
				text, status, callErr := callGeminiModel(client, model, apiKey, jsonData)
				if callErr == nil {
					return text, nil
				}
				lastErr = callErr

				// Model timeout atau 404: langsung pindah ke model cadangan berikutnya tanpa menghabiskan budget waktu di semua key.
				if callErr.Kind == "timeout" || status == http.StatusNotFound {
					tryNextModel = true
					break
				}

				// Key bermasalah (401/403) atau decode/empty: jangan retry key yang sama, lanjut ke key/model lain.
				if status == http.StatusUnauthorized || status == http.StatusForbidden || status == http.StatusBadRequest {
					tryNextModel = true
					break
				}
				if status == http.StatusOK {
					tryNextModel = true
					break
				}

				isTransient := status == 0 || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
				if !isTransient {
					break
				}
				if status >= http.StatusInternalServerError || status == http.StatusTooManyRequests || status == 0 {
					tryNextModel = true
				}
				if attempt < len(geminiRetryBackoffs) && time.Now().Add(geminiRetryBackoffs[attempt]).Before(deadline) {
					time.Sleep(geminiRetryBackoffs[attempt])
				}
			}
			if tryNextModel && lastErr != nil && (lastErr.Kind == "timeout" || lastErr.HTTPStatus == http.StatusNotFound) {
				break
			}
		}
		if !tryNextModel || time.Now().After(deadline) {
			break
		}
	}

	if lastErr == nil {
		return "", &AIError{Kind: "timeout", Detail: "batas waktu permintaan AI tercapai"}
	}
	return "", lastErr
}
