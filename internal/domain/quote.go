package domain

import (
	"context"
	"time"
)

type Quote struct {
	Bid       string
	CreatedAt time.Time
}

type QuoteProvider interface {
	GetUSDBRL(ctx context.Context) (Quote, error)
}

type QuoteRepository interface {
	Save(ctx context.Context, quote Quote) error
}
