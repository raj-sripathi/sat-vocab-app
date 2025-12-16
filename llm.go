package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

type LLMClient struct {
	apiKey string
	client *http.Client
}

type Question struct {
	Word            string   `json:"word"`
	Options         []string `json:"options"`
	CorrectAnswer   string   `json:"correct_answer"`
	CorrectIndex    int      `json:"correct_index"`
	ExampleSentence string   `json:"example_sentence"`
}

func NewLLMClient() *LLMClient {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Warning: OPENAI_API_KEY not set. Please set it to use LLM features.")
	}

	return &LLMClient{
		apiKey: apiKey,
		client: &http.Client{},
	}
}

func (l *LLMClient) GenerateQuestion(word string) (*Question, error) {
	if l.apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY not set")
	}

	// Randomly choose between Ramen (female) and Rio (male)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	useName := "Ramen"
	pronouns := "she/her"
	if r.Intn(2) == 0 {
		useName = "Rio"
		pronouns = "he/him"
	}

	prompt := fmt.Sprintf(`Generate a vocabulary question for the SAT word: "%s"

CRITICAL: You must provide the ACCURATE, dictionary-correct definition. Double-check your answer before responding.

Please provide:
1. Four definition choices:
   - ONE correct definition (the actual, accurate meaning from a dictionary)
   - THREE incorrect but plausible definitions
2. Indicate which one is correct (0-3)
3. An example sentence using the word that includes the name "%s"

Important: %s is the character name (%s pronouns)

Return ONLY a valid JSON object in this exact format, with no additional text:
{
  "word": "%s",
  "options": ["definition1", "definition2", "definition3", "definition4"],
  "correct_answer": "the ACTUAL correct definition",
  "correct_index": 0,
  "example_sentence": "A sentence using the word that includes %s"
}

VERIFICATION CHECKLIST:
- Is the correct_answer the TRUE dictionary definition of "%s"?
- Does the correct_index point to the correct_answer in the options array?
- Are the wrong options clearly incorrect but believable?
- Does the example sentence use the word correctly?

The example sentence MUST include the name "%s" and use the vocabulary word correctly in context. Use %s pronouns.`, word, useName, useName, pronouns, word, useName, word, useName, pronouns)

	requestBody := map[string]interface{}{
		"model": "gpt-4o-mini",
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"response_format": map[string]string{
			"type": "json_object",
		},
		"temperature": 0.7,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+l.apiKey)

	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var apiResponse struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(apiResponse.Choices) == 0 {
		return nil, fmt.Errorf("no choices in API response")
	}

	content := strings.TrimSpace(apiResponse.Choices[0].Message.Content)

	// Parse the question from the response
	var question Question
	if err := json.Unmarshal([]byte(content), &question); err != nil {
		return nil, fmt.Errorf("failed to parse question JSON: %w. Response: %s", err, content)
	}

	// Shuffle the options to randomize the correct answer position
	shuffleOptions(&question)

	return &question, nil
}

// shuffleOptions randomizes the order of options and updates the correct_index
func shuffleOptions(q *Question) {
	// Initialize random seed
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Store the correct answer
	correctAnswer := q.Options[q.CorrectIndex]

	// Create a slice of indices and shuffle them
	indices := make([]int, len(q.Options))
	for i := range indices {
		indices[i] = i
	}

	// Fisher-Yates shuffle
	r.Shuffle(len(indices), func(i, j int) {
		indices[i], indices[j] = indices[j], indices[i]
	})

	// Create new shuffled options
	shuffledOptions := make([]string, len(q.Options))
	for newIndex, oldIndex := range indices {
		shuffledOptions[newIndex] = q.Options[oldIndex]

		// Update correct index if we moved the correct answer
		if oldIndex == q.CorrectIndex {
			q.CorrectIndex = newIndex
		}
	}

	// Update the options
	q.Options = shuffledOptions

	// Verify the correct answer is still at the correct index
	if q.Options[q.CorrectIndex] != correctAnswer {
		// Fallback: find the correct answer in case something went wrong
		for i, opt := range q.Options {
			if opt == correctAnswer {
				q.CorrectIndex = i
				break
			}
		}
	}
}
