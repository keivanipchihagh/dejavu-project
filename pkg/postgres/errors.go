package postgres

import "errors"

var (
	ErrRecordNotFound = errors.New("RecordNotFound")
	ErrDuplicateKey   = errors.New("RecordAlreadyExists")
	ErrUnknownColumn  = errors.New("UnknownColumn")
)
