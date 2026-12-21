package domain

import "errors"

type StoredFile struct {
	Key         string
	ContentType string // from the content signature, not the client
	SizeBytes   int64
}

var (
	ErrUploadNotFound = errors.New("document: upload not found") // unknown, other unit, or already claimed
	ErrUploadInvalid  = errors.New("document: upload invalid")   // wrapped with the reason: too_large, wrong_type, missing, expired
)
