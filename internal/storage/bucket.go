package storage

import (
	"time"
	"uuid"
)

type Bucket struct {
	ID               uuid.UUID
	Name             string
	AllowedMIMETypes []string
	CreatedAt        time.Time
}

func NewDefaultBucket(name string) *Bucket {
	return &Bucket{
		ID:               uuid.NewV4(),
		Name:             name,
		AllowedMIMETypes: []string{"*"},
		CreatedAt:        time.Now(),
	}
}
