package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const clientTimeout = 300 * time.Millisecond

type quoteResponse struct {
	Bid string `json:"bid"`
}

func main() {
	logger := log.New(os.Stdout, "[client] ", log.LstdFlags)

	ctx, cancel := context.WithTimeout(context.Background(), clientTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/cotacao", nil)
	if err != nil {
		logger.Fatalf("Erro ao criar requisição: %v", err)
	}

	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Printf("Erro: timeout ao obter cotação do server (%v)", clientTimeout)
		}
		logger.Fatalf("Erro ao chamar server: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Fatalf("Erro: server retornou status %d: %s", resp.StatusCode, string(body))
	}

	var quote quoteResponse
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		logger.Fatalf("Erro ao decodificar resposta do server: %v", err)
	}

	if quote.Bid == "" {
		logger.Fatal("Erro: campo bid vazio na resposta do server")
	}

	content := fmt.Sprintf("Dólar: %s", quote.Bid)
	if err := os.WriteFile("cotacao.txt", []byte(content), 0o644); err != nil {
		logger.Fatalf("Erro ao salvar arquivo cotacao.txt: %v", err)
	}

	logger.Println("Cotação salva em cotacao.txt")
}
