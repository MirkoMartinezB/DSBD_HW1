package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"gorm.io/gorm"
)

// FavoriteRepository contiene le query GORM per i simboli seguiti dagli utenti
type FavoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

// Add salva la coppia utente/simbolo, il vincolo UNIQUE gestisce anche richieste concorrenti
func (r *FavoriteRepository) Add(ctx context.Context, userID int64, symbol string) error {
	favorite := models.Favorite{UserID: userID, Symbol: symbol}
	err := r.db.WithContext(ctx).Create(&favorite).Error
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return fmt.Errorf("add favorite: %w", err)
	}
	return nil
}

// Remove opera solo sulla coppia indicata, così un utente non tocca i favorites altrui
func (r *FavoriteRepository) Remove(ctx context.Context, userID int64, symbol string) error {
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND symbol = ?", userID, symbol).
		Delete(&models.Favorite{}).Error
	if err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	return nil
}

func (r *FavoriteRepository) List(ctx context.Context, userID int64) ([]models.Favorite, error) {
	var favorites []models.Favorite
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("symbol ASC").
		Find(&favorites).Error
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	return favorites, nil
}

// ListPopularSymbols aggrega i simboli per limitare le richieste
func (r *FavoriteRepository) ListPopularSymbols(ctx context.Context) ([]models.PopularSymbol, error) {
	var symbols []models.PopularSymbol
	err := r.db.WithContext(ctx).
		Model(&models.Favorite{}).
		Select("symbol, COUNT(*) AS favorite_count").
		Group("symbol").
		Order("favorite_count DESC").
		Find(&symbols).Error
	if err != nil {
		return nil, fmt.Errorf("list popular favorite symbols: %w", err)
	}
	return symbols, nil
}
