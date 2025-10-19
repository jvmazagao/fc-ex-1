package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jvmazagao/wallet-app/pkg/database/sqlite"
)

type APIResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

func Serve() {
	db, err := initDb("database.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		getBid(w, r, db)
	})

	http.ListenAndServe(":8080", nil)
}

func initDb(dbPath string) (*sql.DB, error) {
	db, err := sqlite.NewSQLite(dbPath)
	if err != nil {
		return nil, err
	}

	tables := []string{
		`CREATE TABLE IF NOT EXISTS cotacoes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			bid TEXT,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
	}

	err = db.InitTables(tables)
	if err != nil {
		return nil, err
	}

	return db.Db(), nil
}

type ServerResponse struct {
	USDBRL string
}

func getBid(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	price, err := getPrice(r.Context())

	switch {
	case err == context.DeadlineExceeded:
		http.Error(w, "request timed out", http.StatusRequestTimeout)
		return
	case err != nil:
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = storePrice(db, price)
	if err != nil {
		if err == context.DeadlineExceeded {
			http.Error(w, "request timed out", http.StatusRequestTimeout)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := ServerResponse{USDBRL: price.USDBRL.Bid}
	json.NewEncoder(w).Encode(response)
	return
}

func storePrice(db *sql.DB, price APIResponse) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	stmt, err := db.PrepareContext(ctx, "INSERT INTO cotacoes (bid) VALUES (?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx, price.USDBRL.Bid)
	if err != nil {
		return err
	}
	return nil
}

func getPrice(ctx context.Context) (APIResponse, error) {
	timeoutContext, timeout := context.WithTimeout(ctx, 200*time.Millisecond)

	defer timeout()

	req, err := http.NewRequestWithContext(timeoutContext, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return APIResponse{}, fmt.Errorf("failed to get price: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return APIResponse{}, fmt.Errorf("failed to read response body: %w", err)
	}

	var priceResp APIResponse
	if err = json.Unmarshal(body, &priceResp); err != nil {
		return APIResponse{}, fmt.Errorf("failed to unmarshal response body: %w", err)
	}
	return priceResp, nil
}
