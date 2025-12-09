package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type GeminiClient struct {
	url, apiKey string
	client      *http.Client
}

func NewGeminiClient(url, apiKey string) *GeminiClient {
	return &GeminiClient{url: url, apiKey: apiKey, client: &http.Client{Timeout: 60 * time.Second}}
}
func (g *GeminiClient) Generate(ctx context.Context, prompt string, options map[string]any) (string, error) {
	payload := map[string]any{"prompt": prompt}
	if options != nil {
		for k, v := range options {
			payload[k] = v
		}
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", g.url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if g.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+g.apiKey)
	}
	res, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	respBytes, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("gemini status %d: %s", res.StatusCode, string(respBytes))
	}
	var parsed map[string]any
	if err := json.Unmarshal(respBytes, &parsed); err == nil {
		if out, ok := parsed["output"].(string); ok {
			return out, nil
		}
		if txt, ok := parsed["text"].(string); ok {
			return txt, nil
		}
	}
	return string(respBytes), nil
}
