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

// The Shape of the Response
type Response struct {
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func main() {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	scanner := bufio.NewScanner(os.Stdin)

	// 1. Initialize Memory (Context)
	// We start with an empty list of messages
	var history []map[string]string

	fmt.Println("--- Chat Started (I have memory now!) ---")

	for {
		fmt.Print("You > ")
		if !scanner.Scan() {
			break
		}
		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "quit" {
			break
		}

		// 2. Add Your Message to Memory
		// We append the new message to our growing list
		history = append(history, map[string]string{
			"role":    "user",
			"content": userInput,
		})

		// 3. Prepare the Request with the FULL History
		requestData := map[string]interface{}{
			"model":    "google/gemma-3-4b-it:free",
			"messages": history, // Send everything we remember!
		}
		jsonBytes, _ := json.Marshal(requestData)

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

		body, _ := io.ReadAll(resp.Body)
		var result Response
		json.Unmarshal(body, &result)

		if len(result.Choices) > 0 {
			aiResponse := result.Choices[0].Message.Content
			fmt.Println("AI >", aiResponse)

			// 4. Add AI's Answer to Memory
			// Crucial: We must remember what the AI said too!
			history = append(history, map[string]string{
				"role":    "assistant",
				"content": aiResponse,
			})
		} else {
			fmt.Println("Error:", string(body))
		}
		fmt.Println("")
	}
}