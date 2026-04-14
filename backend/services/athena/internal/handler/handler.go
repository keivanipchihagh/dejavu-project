package handler

import "github.com/sirupsen/logrus"

type Handler struct {
	logger *logrus.Entry
}

func NewHandler() *Handler {
	return &Handler{
		logger: logrus.WithField("module", "handler"),
	}
}
