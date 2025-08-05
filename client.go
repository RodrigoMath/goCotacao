package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type BID struct {
	Bid string `json:"bid"`
}

func main() {
	http.HandleFunc("/", clientHandler)
	if err := http.ListenAndServe(":7070", nil); err != nil {
		log.Fatalf("Erro no servidor client: %v", err)
	}
}

func clientHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)

	if err != nil {
		http.Error(w, "Erro na request para /cotacao", http.StatusInternalServerError)
		return
	}

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Println("Timeout ao fazer request para porta 8080/cotacao")
			http.Error(w, "Timeout na requisição para /cotacao", http.StatusGatewayTimeout)
		} else {
			http.Error(w, "Erro ao executar request para /cotacao", http.StatusInternalServerError)
		}
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("Resposta não OK do server: %s - corpo: %s", resp.Status, string(bodyBytes))
		http.Error(w, "Resposta inválida do servidor de cotação", http.StatusBadGateway)
		return
	}

	body, err := io.ReadAll(resp.Body)

	bidStr := strings.TrimSpace(string(body))

	//err = json.Unmarshal(body, &novoBid)

	linha := fmt.Sprintf("Dólar: %s", bidStr)
	if err := os.WriteFile("cotacao.txt", []byte(linha), 0644); err != nil {
		log.Fatalf("Erro salvando arquivo: %v", err)
	}

	fmt.Println(body)

}
