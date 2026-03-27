package main

import (
  "bytes"
  "encoding/json"
  "fmt"
  "net/http"
  "io"
  "bufio"
  "os"
  "github.com/fatih/color"
)

func main() {
	url := "https://router.huggingface.co/v1/chat/completions"
	token := os.Getenv("HUGGINGFACEHUB_API_TOKEN")
	for true{
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("\033[31mТы: \033[0m")
		text, _ := reader.ReadString('\n')

		payload := map[string]interface{}{
			"model": "meta-llama/Meta-Llama-3-8B-Instruct",
			"messages": []map[string]string{
				{"role": "user", "content": text},
			},
		}

		body, _ := json.Marshal(payload)

		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+token) 
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			panic(err)
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)

		type Response struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}

		var result Response
		json.Unmarshal(respBody, &result)
		color.Green("Чатик: ")
		fmt.Println(result.Choices[0].Message.Content)
		
	}

	
}