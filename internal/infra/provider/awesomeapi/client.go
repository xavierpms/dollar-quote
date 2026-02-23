package awesomeapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/xavierpms/dollar-quote/internal/domain"
)

const usdBRLEndpoint = "https://economia.awesomeapi.com.br/json/last/USD-BRL"

type Client struct {
	httpClient *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	return &Client{httpClient: httpClient}
}

type usdbrlResponse struct {
	USDBRL struct {
		Bid string `json:"bid"`
	} `json:"USDBRL"`
}

func (c *Client) GetUSDBRL(ctx context.Context) (domain.Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, usdBRLEndpoint, nil)
	if err != nil {
		return domain.Quote{}, fmt.Errorf("criar request awesomeapi: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.Quote{}, fmt.Errorf("chamar awesomeapi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Quote{}, fmt.Errorf("awesomeapi retornou status %d", resp.StatusCode)
	}

	var data usdbrlResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return domain.Quote{}, fmt.Errorf("decodificar resposta awesomeapi: %w", err)
	}

	if data.USDBRL.Bid == "" {
		return domain.Quote{}, fmt.Errorf("campo bid vazio na resposta da awesomeapi")
	}

	return domain.Quote{
		Bid:       data.USDBRL.Bid,
		CreatedAt: time.Now(),
	}, nil
}
