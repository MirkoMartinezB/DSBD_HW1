package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/marketdata/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrNotInCatalog: il simbolo non esiste in stocks e la chiave esterna lo rifiuta
var ErrNotInCatalog = errors.New("symbol not in catalog")

type TrackedSymbolRepository struct {
	db *gorm.DB
}

func NewTrackedSymbolRepository(db *gorm.DB) *TrackedSymbolRepository {
	return &TrackedSymbolRepository{db: db}
}

func (r *TrackedSymbolRepository) Add(ctx context.Context, symbol string, lastSeenAt time.Time) error {
	trackedSymbol := models.TrackedSymbol{
		Symbol:     symbol,
		LastSeenAt: lastSeenAt,
	}
	return r.Upsert(ctx, trackedSymbol, "last_seen_at")
}

// Upsert utilizza gorm per simulare la query:
// INSERT ... ON CONFLICT (symbol) DO UPDATE SET last_seen_at = ...
// In caso di conflitto aggiorna solo last_seen_at: last_synced_at lo scrive MarkSynced
func (r *TrackedSymbolRepository) Upsert(ctx context.Context, trackedSymbol models.TrackedSymbol, columns ...string) error {
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "symbol"}},
			DoUpdates: clause.AssignmentColumns(columns),
		}).
		Create(&trackedSymbol).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return ErrNotInCatalog
	}
	if err != nil {
		return fmt.Errorf("upsert tracked symbol %s: %w", trackedSymbol.Symbol, err)
	}
	return nil
}

func (r *TrackedSymbolRepository) TraceSync(ctx context.Context, symbol string, syncedAt, nextSyncAt time.Time) error {
	trackedSymbol := models.TrackedSymbol{
		Symbol:       symbol,
		LastSyncedAt: &syncedAt,
		NextSyncAt:   &nextSyncAt,
	}
	return r.Upsert(ctx, trackedSymbol, "last_synced_at", "next_synced_at")
}

// ListSymbolsToUpdate considera unicamente i simboli che sono attualmente seguiti da almeno un utente
// restituendo lo slice dei simboli che devono essere aggiornati basandosi sulla colonna NextSyncAt
func (r *TrackedSymbolRepository) ListSymbolsToUpdate(ctx context.Context, now time.Time) ([]models.TrackedSymbol, error) {
	var stocksToUpdate []models.TrackedSymbol
	err := r.db.WithContext(ctx).
		Where("last_seen_at = (SELECT MAX(last_seen_at) FROM tracked_symbols) AND (next_sync_at IS NULL OR next_sync_at <= ?)", now).
		Order("next_sync_at ASC NULLS FIRST, symbol ASC").
		Find(&stocksToUpdate).Error
	if err != nil {
		return nil, fmt.Errorf("list symbols due for sync: %w", err)
	}
	return stocksToUpdate, nil

}
