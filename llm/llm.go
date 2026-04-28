package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Think  bool   `json:"think"`
}

type generateResponse struct {
	Response string `json:"response"`
	Thinking string `json:"thinking"`
	Done     bool   `json:"done"`
}

func sentimentFromRating(rating int) string {
	switch rating {
	case 1:
		return "very negative, disappointed"
	case 2:
		return "mostly negative, underwhelmed"
	case 3:
		return "mixed, neither loved nor hated it"
	case 4:
		return "positive, enjoyed it"
	case 5:
		return "very positive, loved it"
	default:
		return "neutral"
	}
}

func buildPrompt(title string, overview string, releaseDate string, personality string, rating int) string {
	return fmt.Sprintf(
		`You are a real movieboxd user with this personality: %s

		You just watched "%s" (%s) and gave it %d out of 5 stars.
		Here is the movie overview: %s

		Write a short, casual movie review (2-4 sentences) that:
		- Reflects your personality
		- Matches the sentiment of a %d/5 rating (%s)
		- Sounds like a real person wrote it, not a critic
		- Does NOT start with "I"
		- Does NOT mention the star rating explicitly

		Only output the review text, nothing else.`,
		personality, title, releaseDate, rating, overview, rating, sentimentFromRating(rating),
	)
}

// removes <think>...</think> blocks from the response
func stripThinking(s string) string {
	re := regexp.MustCompile(`(?s)<think>.*?</think>`)
	return strings.TrimSpace(re.ReplaceAllString(s, ""))
}

func GenerateReview(ollamaHost string, model string, title string, overview string, releaseDate string, personality string, rating int) (string, error) {

	// building prompt
	prompt := buildPrompt(title, overview, releaseDate, personality, rating)

	// making request
	reqBody, err := json.Marshal(
		generateRequest{
			Model:  model,
			Prompt: prompt,
			Stream: true,
			Think:  true,
		},
	)
	if err != nil {
		return "", fmt.Errorf("[ERROR] failed to marshal request: %w", err)
	}

	httpClient := &http.Client{Timeout: 5 * time.Minute}
	res, err := httpClient.Post(
		ollamaHost+"/api/generate",
		"application/json",
		bytes.NewReader(reqBody),
	)
	if err != nil {
		return "", fmt.Errorf("[ERROR] ollama request failed")
	}
	defer res.Body.Close()

	// reading the streamed response
	var result strings.Builder
	scanner := bufio.NewScanner(res.Body)
	for scanner.Scan() {
		var genResp generateResponse
		err = json.Unmarshal(scanner.Bytes(), &genResp)
		if err != nil {
			continue
		}

		result.WriteString(genResp.Response)

		if genResp.Done {
			break
		}
	}

	final := result.String()

	err = scanner.Err()
	if err != nil {
		return "", fmt.Errorf("[ERROR] failed to read stream: %w", err)
	}

	return stripThinking(final), nil
}
