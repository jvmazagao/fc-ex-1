package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"text/template"
	"time"

	"github.com/jvmazagao/wallet-app/internal/server"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)

	if err != nil {
		log.Fatalf("Failed to create request: %v", err)
		return
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
		return
	}

	if err != nil {
		if err == context.DeadlineExceeded {
			log.Println("Erro: Timeout to connect to server (300ms)")
		} else {
			log.Printf("Request failed: %v\n", err)
		}
		return
	}

	if res.StatusCode != http.StatusOK {
		log.Printf("Error on server", res.StatusCode)
		return
	}

	var cotacao server.ServerResponse
	if err := json.NewDecoder(res.Body).Decode(&cotacao); err != nil {
		log.Printf("Failed to decode value: %v\n", err)
		return
	}
	defer res.Body.Close()

	err = storeToFile(cotacao.USDBRL)
	if err != nil {
		log.Printf("Failed to store data to file: %v\n", err)
		return
	}

	log.Println("Stored in cotacao.txt")
}

func storeToFile(value string) error {
	priceTemplate := "Dólar {{.}}"

	templ, err := template.New("value").Parse(priceTemplate)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	err = templ.Execute(&buf, value)
	if err != nil {
		return err
	}

	return os.WriteFile("cotacao.txt", buf.Bytes(), 0644)
}
