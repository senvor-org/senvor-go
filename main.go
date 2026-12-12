package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func main() {
	body := strings.NewReader(`{
	  "to": "ada@example.com",
	  "from_name": "Acme",
	  "from_address": "hi@acme.com",
	  "subject": "Welcome to Acme",
	  "html": "<p>Hi Ada, thanks for signing up!</p>",
	  "text": "Hi Ada, thanks for signing up!"
	}`)

	req, _ := http.NewRequest("POST", "https://app.usesenvor.com/api/transactional", body)
	req.Header.Set("Authorization", "Bearer "+os.Getenv("SENVOR_API_KEY"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "welcome/user_123")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		panic(fmt.Sprintf("senvor: %d %s", res.StatusCode, data))
	}
	fmt.Println(string(data))
}
