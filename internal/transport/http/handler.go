package httptransport

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/xavierpms/dollar-quote/internal/domain"
)

type quoteFetcher interface {
	Execute(ctx context.Context) (domain.Quote, error)
}

type Handler struct {
	useCase quoteFetcher
}

func NewHandler(useCase quoteFetcher) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) GetQuote(w http.ResponseWriter, r *http.Request) {
	quote, err := h.useCase.Execute(r.Context())
	if err != nil {
		http.Error(w, "Não foi possível obter a cotação", http.StatusGatewayTimeout)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"bid": quote.Bid,
	})
}
