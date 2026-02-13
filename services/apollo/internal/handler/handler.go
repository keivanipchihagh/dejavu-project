package handler

import (
	"context"
	"errors"
	"math/rand"
	"net/http"

	"github.com/dejavu-project/pkg/jwt"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/apollo/pkg/utils"
	artemisRepositories "github.com/dejavu-project/services/artemis/pkg/repositories"
)

type Handler struct {
	serviceName  string
	Mux          *http.ServeMux
	userRepo     repositories.UserRepository
	backtestRepo artemisRepositories.BacktestRepository
	jwtService   jwt.JwtService
}

func NewHandler(
	serviceName string,
	userRepo repositories.UserRepository,
	backtestRepo artemisRepositories.BacktestRepository,
	jwtService jwt.JwtService,
) *Handler {
	return &Handler{
		serviceName:  serviceName,
		userRepo:     userRepo,
		backtestRepo: backtestRepo,
		jwtService:   jwtService,
	}
}

// SignUp creates a new user and signs in the user
func (h *Handler) SignUp(ctx context.Context, password, email, firstName, lastName string) (string, error) {
	// Check if information are already taken
	existingUser, err := h.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if existingUser != nil {
		return "", errors.New("user already exists")
	}

	// Create user
	hashedPassword := utils.HashPassword(password)
	user := models.User{
		Id:        rand.Int63(),
		Password:  hashedPassword,
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
	}
	err = h.userRepo.Create(ctx, user)
	if err != nil {
		return "", err
	}

	// Sign in the user with the original password
	accessToken, err := h.SignIn(ctx, email, password)
	if err != nil {
		return "", err
	}

	return accessToken, nil
}

// SignIn returns a JWT token for the user
func (h *Handler) SignIn(ctx context.Context, email, password string) (string, error) {

	// Get user
	user, err := h.userRepo.Authenticate(ctx, email, utils.HashPassword(password))
	if err != nil {
		return "", err
	}

	if user == nil {
		return "", errors.New("user not found")
	}

	accessToken, err := h.jwtService.CreateAccessToken(user.Id, rand.Int63(), h.serviceName)
	if err != nil {
		return "", err
	}
	return accessToken, nil
}

