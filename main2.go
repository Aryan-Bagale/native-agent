package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// 1. Define the "Shape" of the JSON so Go can read it
type Response struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")

	// 2. The Data (Same as before)
	jsonBody := `{
		"model": "google/gemma-3-4b-it:free",
		"messages": [{"role": "user", "content": "Tell me a one-line joke."}]
	}`

	req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", strings.NewReader(jsonBody))
	req.Header.Set("Authorization", "Bearer " + apiKey)
	req.Header.Set("Content-Type", "application/json")

	fmt.Println("Asking AI...")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// 3. The New Part: Parse the JSON
	var result Response
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Println("Error parsing JSON:", err)
		return
	}

	// 4. Print ONLY the message
	if len(result.Choices) > 0 {
		fmt.Println("AI says:", result.Choices[0].Message.Content)
	} else {
		fmt.Println("Error from server:", string(body))
	}
}