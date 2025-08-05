package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

type AwesomeAPIResponse struct {
	USDBRL struct {
		Code       string `json:"code"`
		Codein     string `json:"codein"`
		Name       string `json:"name"`
		High       string `json:"high"`
		Low        string `json:"low"`
		VarBid     string `json:"varBid"`
		PctChange  string `json:"pctChange"`
		Bid        string `json:"bid"`
		Ask        string `json:"ask"`
		Timestamp  string `json:"timestamp"`
		CreateDate string `json:"create_date"`
	} `json:"USDBRL"`
}

type BID struct {
	Id         string
	Bid        string
	DtPesquisa time.Time
}

var db *sql.DB

func main() {

	var err error
	db, err = sql.Open("sqlite3", "data/mydatabase.db")
	if err != nil {
		log.Fatal("Erro ao abrir o banco de dados: ", err)
	}
	defer db.Close()

	sqlStmt := `
	CREATE TABLE IF NOT EXISTS bid (
		id TEXT PRIMARY KEY,
		bid TEXT,
		dt_pesquisa DATETIME
	);
	`
	_, err = db.Exec(sqlStmt)
	if err != nil {
		log.Fatal("Erro ao criar a tabela: ", err)
	}
	log.Println("Conexão com o banco de dados estabelecida e tabela 'bid' verificada.")

	http.HandleFunc("/cotacao", handler)
	http.ListenAndServe(":8080", nil)

}

func handler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		log.Printf("Erro ao criar requisição HTTP para Awesome API: %v", err)
		http.Error(w, "Erro interno ao preparar requisição externa", http.StatusInternalServerError)
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			log.Printf("TIMEOUT: Requisição para Awesome API demorou mais de 200ms. Erro: %v", err)
			http.Error(w, "Erro: A API de cotação demorou demais para responder (timeout)", http.StatusGatewayTimeout)
		} else {
			log.Printf("Erro ao fazer requisição HTTP externa (não timeout): %v", err)
			http.Error(w, "Erro ao buscar cotação externa", http.StatusBadGateway)
		}
		return
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)

	var apiResponse AwesomeAPIResponse
	err = json.Unmarshal(body, &apiResponse)
	log.Printf("Corpo da resposta: %s", body)

	if err != nil {
		log.Printf("Erro ao decodificar JSON da Awesome API: %v. Raw body: %s", err, body)
		http.Error(w, "Erro interno ao processar resposta da API externa", http.StatusInternalServerError)
		return
	}

	cotacao := apiResponse.USDBRL.Bid
	if err != nil {
		log.Printf("Erro ao salvar cotação em arquivo: %v", err)
	} else {
		log.Println("Cotação salva em cotacao.txt com sucesso!")
	}
	db, err := sql.Open("sqlite3", "data/mydatabase.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	bid := newCotacao(cotacao)

	insertBid(ctx, db, bid)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, cotacao)

}

func insertBid(parentCtx context.Context, db *sql.DB, bid *BID) error {
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Millisecond)
	defer cancel()

	stmt, err := db.Prepare("insert into bid values($1,$2,$3)")
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, bid.Id, bid.Bid, bid.DtPesquisa)

	if err != nil {
		return err
	}
	return nil
}

func newCotacao(bid string) *BID {
	return &BID{
		Id:         uuid.New().String(),
		Bid:        bid,
		DtPesquisa: time.Now(),
	}
}
