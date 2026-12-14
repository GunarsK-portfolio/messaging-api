package repository

import (
	"context"

	"github.com/GunarsK-portfolio/portfolio-common/models"
	commonrepo "github.com/GunarsK-portfolio/portfolio-common/repository"
	"gorm.io/gorm"
)

// Repository defines the interface for messaging data operations
type Repository interface {
	// Emails (contact form: create, admin: list/get)
	CreateEmail(ctx context.Context, email *models.Email) error
	GetEmails(ctx context.Context) ([]models.Email, error)
	GetEmailByID(ctx context.Context, id int64) (*models.Email, error)

	// Recipients (admin only)
	GetAllRecipients(ctx context.Context) ([]models.Recipient, error)
	GetRecipientByID(ctx context.Context, id int64) (*models.Recipient, error)
	CreateRecipient(ctx context.Context, recipient *models.Recipient) error
	UpdateRecipient(ctx context.Context, recipient *models.Recipient) error
	DeleteRecipient(ctx context.Context, id int64) error
}

type repository struct {
	db *gorm.DB
	*commonrepo.SafeUpdater
}

// New creates a new repository instance
func New(db *gorm.DB) Repository {
	return &repository{
		db:          db,
		SafeUpdater: commonrepo.NewSafeUpdater(db),
	}
}
