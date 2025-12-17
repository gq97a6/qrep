package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	apiEndpoint = "http://10.1.0.2:1234/v1"
	model       = "gpt-3.5-turbo"
	timeout     = 30 * time.Second
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type ChatChoice struct {
	Message Message `json:"message"`
}

type ChatCompletionResponse struct {
	Choices []ChatChoice `json:"choices"`
}

func queryAI(filter string, line string) (bool, error) {
	client := &http.Client{Timeout: timeout}

	prompt := fmt.Sprintf("Is the following a %s? Answer only 'true' or 'false'.\n%s", filter, line)

	request := ChatCompletionRequest{
		Model: model,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	body, err := json.Marshal(request)
	if err != nil {
		return false, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := client.Post(
		apiEndpoint+"/chat/completions",
		"application/json",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return false, fmt.Errorf("failed to query AI: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var response ChatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Choices) == 0 {
		return false, fmt.Errorf("no choices in response")
	}

	answer := strings.ToLower(strings.TrimSpace(response.Choices[0].Message.Content))

	return strings.Contains(answer, "true"), nil
}

func main() {
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Usage: qrep <filter>\n")
		fmt.Fprintf(os.Stderr, "Example: cat file.txt | qrep \"color\"\n")
		os.Exit(1)
	}

	filter := args[0]

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()

		match, err := queryAI(filter, line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if match {
			fmt.Println(line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
		os.Exit(1)
	}
}
