package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kumartushar0605/caresync-go-backend/internal/models"
)

type GeminiService struct {
	APIKey string
	Model  string
	Client *http.Client
}

func NewGeminiService(apiKey, model string) *GeminiService {
	return &GeminiService{
		APIKey: apiKey,
		Model:  model,
		Client: &http.Client{Timeout: 15 * time.Second},
	}
}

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
}

func (g *GeminiService) AnalyzeSymptoms(ctx context.Context, symptoms string) (*models.AIRecommendation, error) {
	// Fallback rule-based response if GEMINI_API_KEY is not configured
	if g.APIKey == "" || g.APIKey == "your_gemini_api_key_here" {
		return fallbackAnalysis(symptoms), nil
	}

	prompt := fmt.Sprintf(`You are a medical triage assistant. Analyze the following patient symptoms and respond ONLY with a valid JSON object (no markdown fences) matching this exact schema:
{
  "recommended_department": "e.g., Cardiology, Neurology, Orthopedics, Pediatrics, General Medicine, Emergency",
  "urgency_level": "Low | Moderate | High | Emergency",
  "reasoning": "Brief explanation of why this department fits",
  "first_aid_tips": ["tip 1", "tip 2"]
}

Patient symptoms: %s`, symptoms)

	reqBody := geminiRequest{
		Contents: []geminiContent{
			{Parts: []geminiPart{{Text: prompt}}},
		},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", g.Model, g.APIKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var gResp geminiResponse
	if err := json.Unmarshal(bodyBytes, &gResp); err != nil {
		return nil, err
	}

	if len(gResp.Candidates) == 0 || len(gResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("empty response from Gemini API")
	}

	rawText := strings.TrimSpace(gResp.Candidates[0].Content.Parts[0].Text)
	rawText = strings.TrimPrefix(rawText, "```json")
	rawText = strings.TrimPrefix(rawText, "```")
	rawText = strings.TrimSuffix(rawText, "```")
	rawText = strings.TrimSpace(rawText)

	var recommendation models.AIRecommendation
	if err := json.Unmarshal([]byte(rawText), &recommendation); err != nil {
		return nil, fmt.Errorf("failed to parse Gemini JSON: %w", err)
	}

	return &recommendation, nil
}

func fallbackAnalysis(symptoms string) *models.AIRecommendation {
	lower := strings.ToLower(symptoms)
	switch {
	case strings.Contains(lower, "chest") || strings.Contains(lower, "heart"):
		return &models.AIRecommendation{
			RecommendedDepartment: "Cardiology",
			UrgencyLevel:          "Emergency",
			Reasoning:             "Chest or heart-related symptoms require immediate cardiac evaluation.",
			FirstAidTips:          []string{"Sit upright and stay calm", "Call emergency services if pain radiates or breathing worsens"},
		}
	case strings.Contains(lower, "fracture") || strings.Contains(lower, "bone") || strings.Contains(lower, "joint"):
		return &models.AIRecommendation{
			RecommendedDepartment: "Orthopedics",
			UrgencyLevel:          "Moderate",
			Reasoning:             "Bone or joint trauma is best evaluated by an orthopedic specialist.",
			FirstAidTips:          []string{"Immobilize the affected area", "Apply a cold compress to reduce swelling"},
		}
	case strings.Contains(lower, "headache") || strings.Contains(lower, "dizzy") || strings.Contains(lower, "seizure"):
		return &models.AIRecommendation{
			RecommendedDepartment: "Neurology",
			UrgencyLevel:          "High",
			Reasoning:             "Neurological symptoms should be assessed promptly by a neurologist.",
			FirstAidTips:          []string{"Rest in a quiet, dark room", "Seek urgent care if accompanied by weakness or slurred speech"},
		}
	default:
		return &models.AIRecommendation{
			RecommendedDepartment: "General Medicine",
			UrgencyLevel:          "Low",
			Reasoning:             "General symptoms can be evaluated by a primary care physician.",
			FirstAidTips:          []string{"Stay hydrated and rest", "Monitor temperature and symptom progression"},
		}
	}
}
