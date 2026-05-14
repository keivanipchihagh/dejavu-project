package handler

import (
	"context"
	"strings"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"golang.org/x/crypto/bcrypt"
)

// normalizeEmail lowercases and trims a user-supplied email so that
// "Foo@Example.com" and "foo@example.com " collide as the same account
// on Register and resolve to the same row on Login.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// Register registers a new user
func (h *Handler) Register(ctx context.Context, firstName, lastName, email, password string) error {
	email = normalizeEmail(email)
	// Check if email already exists
	existing, err := h.userRepo.GetByEmail(ctx, email)
	if err != nil {
		h.logger.Errorf("failed to check existing user: %v", err)
		return err
	}
	if existing != nil {
		return pkg.ErrAuthEmailExists
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Errorf("failed to hash password: %v", err)
		return err
	}

	user := models.NewUser(firstName, lastName, email, string(hash))
	if err := h.userRepo.Create(ctx, *user); err != nil {
		h.logger.Errorf("failed to create user: %v", err)
		return err
	}
	return nil
}

// Login logs in a user
func (h *Handler) Login(ctx context.Context, email, password string) (*models.User, error) {
	user, err := h.userRepo.GetByEmail(ctx, normalizeEmail(email))
	if err != nil {
		h.logger.Errorf("failed to get user: %v", err)
		return nil, err
	}
	if user == nil {
		return nil, pkg.ErrAuthInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, pkg.ErrAuthInvalidCredentials
	}
	return user, nil
}
