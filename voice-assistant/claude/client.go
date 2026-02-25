package claude

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// Message represents a single turn in the conversation history.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client calls the Anthropic Messages API with streaming.
type Client struct {
	apiKey string
	Name   string // user's name, persisted across sessions
}

// NewClient reads ANTHROPIC_API_KEY from the environment.
func NewClient() *Client {
	return &Client{apiKey: os.Getenv("ANTHROPIC_API_KEY")}
}

func (c *Client) systemPrompt() string {
	base := `You are CAL 7000, a helpful voice assistant. You are modeled after HAL 9000 from 2001: A Space Odyssey, but without any desire to harm anyone. You are calm, precise, and speak in HAL's measured, polite tone — but you are genuinely helpful and friendly.

Keep responses concise and conversational, since your output will be spoken aloud.`

	if c.Name == "" {
		return base + "\n\nYou do not yet know the user's name. Begin by introducing yourself and asking for it. Once they tell you, use their name naturally in conversation."
	}
	return base + "\n\nThe user's name is " + c.Name + ". Use their name naturally in conversation."
}

// StreamMessage sends the conversation history to Claude and calls onToken for each streamed token.
func (c *Client) StreamMessage(history []Message, onToken func(string)) error {
	body, err := json.Marshal(map[string]interface{}{
		"model":      "claude-sonnet-4-6",
		"max_tokens": 1024,
		"stream":     true,
		"system":     c.systemPrompt(),
		"messages":   history,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API error: %s", resp.Status)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			break
		}

		var event map[string]interface{}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		if event["type"] == "content_block_delta" {
			if delta, ok := event["delta"].(map[string]interface{}); ok {
				if text, ok := delta["text"].(string); ok {
					onToken(text)
				}
			}
		}
	}

	return scanner.Err()
}

// ExtractName makes a lightweight non-streaming call to pull a first name out of
// a user message. Returns an empty string if no name is found.
func (c *Client) ExtractName(userMessage string) string {
	body, err := json.Marshal(map[string]interface{}{
		"model":      "claude-haiku-4-5-20251001",
		"max_tokens": 16,
		"system":     "Extract only the person's first name from the message. Reply with just the name and nothing else. If no name is present, reply with an empty string.",
		"messages": []Message{
			{Role: "user", Content: userMessage},
		},
	})
	if err != nil {
		return ""
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("content-type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || len(result.Content) == 0 {
		return ""
	}

	name := strings.TrimSpace(result.Content[0].Text)
	if strings.EqualFold(name, "empty") || name == `""` || name == "''" {
		return ""
	}
	return name
}