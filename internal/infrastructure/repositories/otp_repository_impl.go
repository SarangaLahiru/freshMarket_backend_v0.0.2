package repositories

import (
	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type otpRepositoryImpl struct {
	db *gorm.DB
}

func NewOTPRepository(db *gorm.DB) repositories.OTPRepository {
	return &otpRepositoryImpl{db: db}
}

func (r *otpRepositoryImpl) Create(otp *entities.OTP) error {
	return r.db.Create(otp).Error
}

func (r *otpRepositoryImpl) GetByID(id uuid.UUID) (*entities.OTP, error) {
	var otp entities.OTP
	err := r.db.Where("id = ?", id).First(&otp).Error
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (r *otpRepositoryImpl) GetValidOTP(email string, otpCode string) (*entities.OTP, error) {
	var otp entities.OTP
	err := r.db.Where("email = ? AND otp_code = ? AND is_used = ? AND expires_at > ?", 
		email, otpCode, false, time.Now()).First(&otp).Error
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (r *otpRepositoryImpl) MarkAsUsed(id uuid.UUID) error {
	return r.db.Model(&entities.OTP{}).Where("id = ?", id).Update("is_used", true).Error
}

func (r *otpRepositoryImpl) CleanupExpired() error {
	return r.db.Where("expires_at < ? OR is_used = ?", time.Now(), true).Delete(&entities.OTP{}).Error
}