package sqlite

import (
	"context"
	"fmt"
	"time"

	"github.com/xavierpms/dollar-quote/internal/domain"
	"gorm.io/gorm"
)

type QuoteRecord struct {
	ID        uint      `gorm:"primaryKey"`
	Bid       string    `gorm:"type:text;not null"`
	CreatedAt time.Time `gorm:"not null"`
}

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) AutoMigrate() error {
	if err := r.db.AutoMigrate(&QuoteRecord{}); err != nil {
		return fmt.Errorf("migrar tabela de cotacoes: %w", err)
	}

	return nil
}

func (r *Repository) Save(ctx context.Context, quote domain.Quote) error {
	record := QuoteRecord{
		Bid:       quote.Bid,
		CreatedAt: quote.CreatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return fmt.Errorf("persistir cotacao: %w", err)
	}

	return nil
}
