package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/MirkoMartinezB/DSBD_HW1/internal/identity/models"
	"gorm.io/gorm"
)

// ErrDuplicate normalizza il conflitto con un vincolo UNIQUE in un errore del repository.
var ErrDuplicate = errors.New("record already exists")

// UserRepository contiene le query GORM per gli utenti; non applica regole HTTP o di business.
type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create salva l'utente. WithContext propaga al database cancellazione e deadline della richiesta.
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// FindByEmail usa un parametro separato dal testo SQL, evitando di concatenare input utente.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID int64, at time.Time) error {
	result := r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", userID).
		Update("last_login_at", at)
	if result.Error != nil {
		return fmt.Errorf("update last login: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
