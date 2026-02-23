package main

import (
	"log"
	"net/http"
	"os"

	"github.com/xavierpms/dollar-quote/internal/infra/provider/awesomeapi"
	sqliterepo "github.com/xavierpms/dollar-quote/internal/infra/storage/sqlite"
	httptransport "github.com/xavierpms/dollar-quote/internal/transport/http"
	"github.com/xavierpms/dollar-quote/internal/usecase"
	gormsqlite "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	logger := log.New(os.Stdout, "[server] ", log.LstdFlags)

	db, err := gorm.Open(gormsqlite.Open("quotes.db"), &gorm.Config{})
	if err != nil {
		logger.Fatalf("erro ao abrir banco sqlite: %v", err)
	}

	quoteRepo := sqliterepo.NewRepository(db)
	if err := quoteRepo.AutoMigrate(); err != nil {
		logger.Fatalf("erro ao migrar banco: %v", err)
	}

	provider := awesomeapi.NewClient(&http.Client{})
	quoteUseCase := usecase.NewFetchDollarQuoteUseCase(provider, quoteRepo, logger)
	handler := httptransport.NewHandler(quoteUseCase)

	mux := http.NewServeMux()
	mux.HandleFunc("/cotacao", handler.GetQuote)

	logger.Println("servidor iniciado na porta :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		logger.Fatalf("erro ao iniciar servidor: %v", err)
	}
}
