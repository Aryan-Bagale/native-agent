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
	var history []map[string]string

	fmt.Println("--- Chat Started (Memory + Auto-Pruning) ---")

	for {
		fmt.Print("You > ")
		if !scanner.Scan() {
			break
		}
		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "quit" {
			break
		}

		// 1. Add User Input to History
		history = append(history, map[string]string{
			"role":    "user",
			"content": userInput,
		})

		// 2. THE NEW PART: Prune History
		// If we remember more than 10 lines of text, forget the old stuff.
		if len(history) > 10 {
			// Keep only the last 10 items
			history = history[len(history)-10:]
			fmt.Println("(Old memories deleted to save space...)")
		}

		// 3. Send the (now Pruned) History
		requestData := map[string]interface{}{
			"model":    "google/gemma-3-4b-it:free",
			"messages": history,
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
			fmt.Println("") 

			// 4. Add AI Response to History
			history = append(history, map[string]string{
				"role":    "assistant",
				"content": aiResponse,
			})
		} else {
			fmt.Println("Error:", string(body))
		}
	}
}