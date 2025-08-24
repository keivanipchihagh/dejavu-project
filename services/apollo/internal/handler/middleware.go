package handler

import (
	"context"
	"net/http"

	"github.com/sirupsen/logrus"
)

type ContextKey interface{}

var (
	UserContextKey ContextKey = "user"
)

// withMiddleware is a middleware that adds common data to request context
func (h *Handler) withMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get the user information
		user, err := h.userRepo.GetById(h.ctx, 1)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			logrus.WithError(err).Error("failed to get user")
			return
		}

		// Add user to request context
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		r = r.WithContext(ctx)

		// Call the next handler
		next(w, r)
	}
}

// getUserFromContext is a helper function to extract user from context
func (h *Handler) getUserFromContext(r *http.Request) interface{} {
	return r.Context().Value(UserContextKey)
}
