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

// 1. Define Colors (Standard ANSI Codes)
const (
	Cyan   = "\033[36m"
	Yellow = "\033[33m"
	Reset  = "\033[0m"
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

	// Print a Welcome Message in Cyan
	fmt.Println(Cyan + "--- AI Agent v1.0 (Ready) ---" + Reset)
	fmt.Println("Type 'quit' to exit.")
	fmt.Println("-----------------------------")

	for {
		// 2. Print "You >" in Color
		fmt.Print(Cyan + "You > " + Reset)
		
		if !scanner.Scan() {
			break
		}
		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "quit" {
			break
		}

		history = append(history, map[string]string{
			"role":    "user",
			"content": userInput,
		})

		if len(history) > 10 {
			history = history[len(history)-10:]
		}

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
			
			// 3. Print "AI >" in Yellow
			fmt.Println(Yellow + "AI > " + Reset + aiResponse)
			fmt.Println("") 

			history = append(history, map[string]string{
				"role":    "assistant",
				"content": aiResponse,
			})
		} else {
			fmt.Println("Error:", string(body))
		}
	}
}