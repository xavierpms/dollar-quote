package usecase

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/xavierpms/dollar-quote/internal/domain"
)

const (
	apiTimeout = 200 * time.Millisecond
	dbTimeout  = 10 * time.Millisecond
)

type FetchDollarQuoteUseCase struct {
	provider domain.QuoteProvider
	repo     domain.QuoteRepository
	logger   *log.Logger
}

func NewFetchDollarQuoteUseCase(provider domain.QuoteProvider, repo domain.QuoteRepository, logger *log.Logger) *FetchDollarQuoteUseCase {
	return &FetchDollarQuoteUseCase{
		provider: provider,
		repo:     repo,
		logger:   logger,
	}
}

func (uc *FetchDollarQuoteUseCase) Execute(ctx context.Context) (domain.Quote, error) {
	apiCtx, cancelAPI := context.WithTimeout(ctx, apiTimeout)
	defer cancelAPI()

	quote, err := uc.provider.GetUSDBRL(apiCtx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			uc.logger.Printf("erro: timeout ao consultar API de cotacao (%v)", apiTimeout)
		}
		return domain.Quote{}, err
	}

	dbCtx, cancelDB := context.WithTimeout(ctx, dbTimeout)
	defer cancelDB()

	err = uc.repo.Save(dbCtx, quote)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			uc.logger.Printf("erro: timeout ao persistir cotacao no banco (%v)", dbTimeout)
		}
		return domain.Quote{}, err
	}

	return quote, nil
}
