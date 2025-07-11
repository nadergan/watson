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

// analyzeWithOpenAI sends the pod information to OpenAI for analysis
func (w *Watson) analyzeWithOpenAI(ctx context.Context, podInfo, logs, events string, logLines int) (*WatsonHealthAnalysis, error) {
	prompt := fmt.Sprintf(`You are Watson, an AI-powered Kubernetes expert specializing in pod health analysis. Based on the following comprehensive information, provide a JSON response with health analysis.

Pod Information with Watson Enhanced Analysis:
%s

Recent Logs (last %d lines):
%s

Recent Events:
%s

The pod has already been analyzed by Watson's automated systems that provided component scores. Use this information along with the logs and events to provide your expert analysis.

Analyze this pod and provide a JSON response with the following structure, including a health score, status, identified issues, recommendations, and a detailed analysis with suggested commands if needed:
{
  "health_score": <0-100 integer>,
  "status": "<Healthy|Warning|Critical|Error>",
  "issues": ["<array of identified issues>"],
  "recommendations": ["<array of specific recommendations to fix issues>"],
  "detailed_analysis": "<detailed explanation of the pod's health status>"
}

Health Score Guidelines:
- 90-100: Healthy - No issues detected
- 70-89: Warning - Minor issues or potential concerns
- 50-69: Critical - Moderate issues requiring attention
- 25-49: Error - Significant problems affecting functionality
- 0-24: Error - Severe issues requiring immediate attention

Consider all factors including:
- Pre-computed Watson component scores (events, resources, restarts, probes, security)
- Container restart counts and patterns
- Error messages in logs
- Resource constraints and configuration
- Pod phase and conditions
- Event types and messages
- Health probe configurations
- Security configurations
- Performance indicators
- Crash loop detection results

Focus on issues not already captured by Watson's automated analysis and provide actionable recommendations. If Watson's automated analysis shows concerning patterns, incorporate that into your assessment.

Respond with ONLY the JSON object, no additional text.`, podInfo, logLines, logs, events)

	reqBody := OpenAIRequest{
		Model: w.config.OpenAI.Model,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("Watson failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+w.config.OpenAI.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Watson failed to read response: %w", err)
	}

	var openAIResp OpenAIResponse
	if err := json.Unmarshal(body, &openAIResp); err != nil {
		return nil, fmt.Errorf("Watson failed to unmarshal response: %w", err)
	}

	if openAIResp.Error != nil {
		return nil, fmt.Errorf("Watson OpenAI API error: %s", openAIResp.Error.Message)
	}

	if len(openAIResp.Choices) == 0 {
		return nil, fmt.Errorf("Watson received no choices in OpenAI response")
	}

	// Parse the JSON response from OpenAI
	var analysis WatsonHealthAnalysis
	if err := json.Unmarshal([]byte(openAIResp.Choices[0].Message.Content), &analysis); err != nil {
		return nil, fmt.Errorf("Watson failed to parse analysis JSON: %w", err)
	}

	return &analysis, nil
}