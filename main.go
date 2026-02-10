package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	// 1. Get your API Key
	apiKey := os.Getenv("OPENROUTER_API_KEY")

	// 2. The Data to Send (We write the JSON manually as a string)
	// We are asking the model "google/gemma-3-4b-it:free" to say "Hello".
	jsonBody := `{
		"model": "google/gemma-3-4b-it:free",
		"messages": [{"role": "user", "content": "Say Hello"}]
	}`

	// 3. Create the Request
	req, _ := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", strings.NewReader(jsonBody))
	req.Header.Set("Authorization", "Bearer " + apiKey)
	req.Header.Set("Content-Type", "application/json")

	// 4. Send the Request
	fmt.Println("Sending request...")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	// 5. Print the Raw Answer
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(string(body))
}