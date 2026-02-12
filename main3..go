package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// 1. The Shape of the Response (Same as Step 2)
type Response struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("--- Chat Started (Type 'quit' to exit) ---")

	// 2. The Infinite Loop
	for {
		fmt.Print("You > ")
		
		// Read what you type
		if !scanner.Scan() {
			break
		}
		userInput := strings.TrimSpace(scanner.Text())

		if userInput == "quit" {
			break
		}

		// 3. Create the JSON Data dynamically
		// We use a "Map" here to safely package your text into JSON
		requestData := map[string]interface{}{
			"model": "google/gemma-3-4b-it:free",
			"messages": []map[string]string{
				{"role": "user", "content": userInput},
			},
		}
		jsonBytes, _ := json.Marshal(requestData)

		// 4. Send the Request
		req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewBuffer(jsonBytes))
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			fmt.Println("Network Error:", err)
			continue
		}
		defer resp.Body.Close()

		// 5. Read and Print Response
		body, _ := io.ReadAll(resp.Body)
		
		var result Response
		json.Unmarshal(body, &result)

		if len(result.Choices) > 0 {
			fmt.Println("AI >", result.Choices[0].Message.Content)
		} else {
			fmt.Println("Error:", string(body))
		}
		fmt.Println("") // Empty line for spacing
	}
}