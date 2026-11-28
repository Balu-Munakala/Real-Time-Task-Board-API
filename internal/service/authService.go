package service

import (
	"time"

	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/dto"
	apperror "github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/error"
	"github.com/Balu-Munakala/Real-Time-Task-Board-API/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	bcryptCost = 10
)

type AuthService struct {
	AuthRepo *repository.AuthRepository
	jwtKey   string
}

func NewAuthService(authRepository *repository.AuthRepository, jwtSecretKey string) *AuthService {
	return &AuthService{
		AuthRepo: authRepository,
		jwtKey:   jwtSecretKey,
	}
}

func (s *AuthService) RegisterUser(ctx *gin.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
	var res dto.UserResponse
	hash, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	req.Password = hash
	err = s.AuthRepo.RegisterUser(ctx, req, &res)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func hashPassword(password string) (string, error) {
	bytePassword := []byte(password)
	byteHash, err := bcrypt.GenerateFromPassword(bytePassword, bcryptCost)
	if err != nil {
		return "", err
	}
	return string(byteHash), err
}

func verifyHash(hashedPassword []byte, password []byte) bool {
	err := bcrypt.CompareHashAndPassword(hashedPassword, password)
	if err != nil {
		return false
	}
	return true
}

func (s *AuthService) Login(ctx *gin.Context, req dto.LoginRequest) (string, error) {
	password := req.Password
	var res dto.LoginResponse

	if err := s.AuthRepo.Login(ctx, req, &res); err != nil {
		return "", apperror.ErrInternalServer
	}
	if ok := verifyHash([]byte(res.Password), []byte(password)); !ok {
		return "", apperror.ErrInvalidCred
	}

	claims := &dto.MyClaims{
		Id:       res.Id,
		Username: res.Username,
		Email:    res.Email,
		Role:     res.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtKey))
	if err != nil {
		return "", err
	}

	return signedToken, nil
}
