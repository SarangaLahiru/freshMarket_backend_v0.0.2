package repositories

import (
	"ecommerce-api/internal/domain/entities"

	"github.com/google/uuid"
)

type OTPRepository interface {
	Create(otp *entities.OTP) error
	GetByID(id uuid.UUID) (*entities.OTP, error)
	GetValidOTP(email string, otpCode string) (*entities.OTP, error)
	MarkAsUsed(id uuid.UUID) error
	CleanupExpired() error
}