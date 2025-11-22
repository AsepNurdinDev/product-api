package service

import (
	"errors"
	"os"
	"product-api/internal/domain"
	"product-api/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Register(user domain.User) (domain.User, error)
	Login(email, password string) (string, error) // return token JWT
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{userRepo: repo}
}

// Register : mendaftarkan user baru
func (s *userService) Register(user domain.User) (domain.User, error) {

	// Validasi sederhana
	if user.Email == "" || user.Password == "" {
		return user, errors.New("email dan password tidak boleh kosong")
	}

	// Cek apakah email sudah dipakai
	_, err := s.userRepo.FindByEmail(user.Email)
	if err == nil {
		return user, errors.New("email sudah digunakan")
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return user, errors.New("gagal hash password")
	}

	user.Password = string(hashed)

	// Simpan ke database
	newUser, err := s.userRepo.Create(user)
	if err != nil {
		return user, err
	}

	return newUser, nil
}

// Login : mencocokkan password dan membuat JWT token
func (s *userService) Login(email, password string) (string, error) {

	// Cari user berdasarkan email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("email tidak terdaftar")
	}

	// Cocokkan password input vs hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("password salah")
	}

	// Buat JWT token
	secret := []byte(os.Getenv("JWT_SECRET"))

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 12).Unix(), // expired 12 jam
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(secret)
	if err != nil {
		return "", err
	}

	return signed, nil
}