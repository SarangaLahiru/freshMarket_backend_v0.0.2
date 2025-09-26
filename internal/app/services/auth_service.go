package services

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"ecommerce-api/internal/domain/entities"
	"ecommerce-api/internal/domain/repositories"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repositories.UserRepository
	otpRepo  repositories.OTPRepository
	roleRepo repositories.RoleRepository
	orgRepo  repositories.OrganizationRepository
}

type JWTClaims struct {
	UserID         uuid.UUID  `json:"user_id"`
	OrganizationID *uuid.UUID `json:"organization_id"`
	Roles          []string   `json:"roles"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Name           string     `json:"name" binding:"required"`
	Email          string     `json:"email" binding:"required,email"`
	Phone          *string    `json:"phone"`
	Password       string     `json:"password" binding:"required,min=6"`
	OrganizationID *uuid.UUID `json:"organization_id"`
}

type SendOTPRequest struct {
	Email string  `json:"email" binding:"required,email"`
	Phone *string `json:"phone"`
}

type VerifyOTPRequest struct {
	OtpId string `json:"otpId" binding:"required"`
	Otp   string `json:"otp" binding:"required"`
}

func NewAuthService(userRepo repositories.UserRepository, otpRepo repositories.OTPRepository,
	roleRepo repositories.RoleRepository, orgRepo repositories.OrganizationRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		otpRepo:  otpRepo,
		roleRepo: roleRepo,
		orgRepo:  orgRepo,
	}
}

func (s *AuthService) Login(req *LoginRequest) (*entities.User, string, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		slog.Error("Failed to get user by email", "error", err)
		return nil, "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		slog.Error("Invalid password", "error", err)
		return nil, "", errors.New("invalid credentials")
	}

	token, err := s.generateToken(user.ID, user.OrganizationID)
	if err != nil {
		slog.Error("Failed to generate token", "error", err)
		return nil, "", errors.New("failed to generate token")
	}

	return user, token, nil
}

func (s *AuthService) Register(req *RegisterRequest, orgID *uuid.UUID) (*entities.User, string, error) {
	// Check if user already exists
	if _, err := s.userRepo.GetByEmail(req.Email); err == nil {
		return nil, "", errors.New("user already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("Failed to hash password", "error", err)
		return nil, "", errors.New("failed to hash password")
	}

	// Use orgID from parameter if provided, otherwise from request
	finalOrgID := orgID
	if finalOrgID == nil && req.OrganizationID != nil {
		finalOrgID = req.OrganizationID
	}

	// Create user
	user := &entities.User{
		Name:           req.Name,
		Email:          req.Email,
		Phone:          req.Phone,
		PasswordHash:   string(hashedPassword),
		OrganizationID: finalOrgID,
		IsVerified:     false,
	}

	if err := s.userRepo.Create(user); err != nil {
		slog.Error("Failed to create user", "error", err)
		return nil, "", errors.New("failed to create user")
	}

	// Assign customer role
	customerRole, err := s.roleRepo.GetByName("customer")
	if err != nil {
		slog.Error("Failed to get customer role", "error", err)
		return nil, "", errors.New("failed to assign role")
	}

	userRole := &entities.UserRole{
		UserID:         user.ID,
		RoleID:         customerRole.ID,
		OrganizationID: finalOrgID,
	}

	if err := s.userRepo.CreateUserRole(userRole); err != nil {
		slog.Error("Failed to create user role", "error", err)
		return nil, "", errors.New("failed to assign role")
	}

	token, err := s.generateToken(user.ID, finalOrgID)
	if err != nil {
		slog.Error("Failed to generate token", "error", err)
		return nil, "", errors.New("failed to generate token")
	}

	return user, token, nil
}

func (s *AuthService) SendOTP(req *SendOTPRequest, orgID *uuid.UUID) (string, error) {
	// Generate 6-digit OTP
	otpCode, err := s.generateOTP()
	if err != nil {
		slog.Error("Failed to generate OTP", "error", err)
		return "", errors.New("failed to generate OTP")
	}

	// Create OTP record
	otp := &entities.OTP{
		OrganizationID: orgID,
		Email:          &req.Email,
		OTPCode:        otpCode,
		ExpiresAt:      time.Now().Add(15 * time.Minute), // 15 minutes expiry
		IsUsed:         false,
	}

	if err := s.otpRepo.Create(otp); err != nil {
		slog.Error("Failed to create OTP", "error", err)
		return "", errors.New("failed to create OTP")
	}

	// In production, send OTP via email/SMS
	slog.Info("OTP generated", "email", req.Email, "otp", otpCode, "otp_id", otp.ID)

	return otp.ID.String(), nil
}

func (s *AuthService) VerifyOTP(req *VerifyOTPRequest) error {
	otpID, err := uuid.Parse(req.OtpId)
	if err != nil {
		return errors.New("invalid OTP ID")
	}

	otp, err := s.otpRepo.GetByID(otpID)
	if err != nil {
		slog.Error("Failed to get OTP", "error", err)
		return errors.New("invalid OTP")
	}

	if otp.IsUsed {
		return errors.New("OTP already used")
	}

	if time.Now().After(otp.ExpiresAt) {
		return errors.New("OTP expired")
	}

	if otp.OTPCode != req.Otp {
		return errors.New("invalid OTP code")
	}

	// Mark OTP as used
	if err := s.otpRepo.MarkAsUsed(otpID); err != nil {
		slog.Error("Failed to mark OTP as used", "error", err)
		return errors.New("failed to verify OTP")
	}

	// Mark user as verified if email matches
	if otp.Email != nil {
		if user, err := s.userRepo.GetByEmail(*otp.Email); err == nil {
			user.IsVerified = true
			s.userRepo.Update(user)
		}
	}

	return nil
}

func (s *AuthService) GetUserByID(userID uuid.UUID) (*entities.User, error) {
	return s.userRepo.GetByID(userID)
}

func (s *AuthService) ValidateToken(tokenString string) (*JWTClaims, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT secret not configured")
	}

	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token")
}

func (s *AuthService) generateToken(userID uuid.UUID, orgID *uuid.UUID) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", errors.New("JWT secret not configured")
	}

	expiryStr := os.Getenv("JWT_EXPIRY")
	if expiryStr == "" {
		expiryStr = "24h"
	}

	expiry, err := time.ParseDuration(expiryStr)
	if err != nil {
		expiry = 24 * time.Hour
	}

	// Get user roles
	_, userRoles, err := s.userRepo.GetUserWithRoles(userID)
	if err != nil {
		slog.Error("Failed to get user roles", "error", err)
		return "", errors.New("failed to get user roles")
	}

	roles := make([]string, len(userRoles))
	for i, userRole := range userRoles {
		role, err := s.roleRepo.GetByID(userRole.RoleID)
		if err != nil {
			continue
		}
		roles[i] = role.Name
	}

	claims := &JWTClaims{
		UserID:         userID,
		OrganizationID: orgID,
		Roles:          roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func (s *AuthService) generateOTP() (string, error) {
	bytes := make([]byte, 3)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Convert to 6-digit number
	num := int(bytes[0])<<16 | int(bytes[1])<<8 | int(bytes[2])
	otp := num % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

func (s *AuthService) HasRole(roles []string, roleName string) bool {
	for _, role := range roles {
		if role == roleName {
			return true
		}
	}
	return false
}

func (s *AuthService) RefreshToken(tokenString string) (string, error) {
	claims, err := s.ValidateToken(tokenString)
	if err != nil {
		return "", err
	}

	// Generate new token with same claims but updated expiry
	return s.generateToken(claims.UserID, claims.OrganizationID)
}
