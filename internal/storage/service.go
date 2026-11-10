// Package storage contains bucket and object related logic
package storage

import (
	"crypto/sha512"
	"errors"
)

type Service struct {
	repository *Repository
	fileSystem *FileSystem
}

func NewService(r *Repository, fs *FileSystem) *Service {
	return &Service{
		repository: r,
		fileSystem: fs,
	}
}

func (s *Service) UpsertBucket(bucket string, allowedMIMETypes []string) error {
	_, err := s.repository.GetBucket(bucket)
	if err != nil && !errors.Is(err, ErrBucketNotFound) {
		return err
	}

	if errors.Is(err, ErrBucketNotFound) {
		newBucket := NewDefaultBucket(bucket)
		if allowedMIMETypes != nil {
			newBucket.AlloweMIMETypes = allowedMIMETypes
		}

		if err := s.repository.InsertBucket(newBucket); err != nil {
			return err
		}

		if err := s.fileSystem.UpsertBucket(newBucket); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) UpsertObject(
	bucket, name, contentType string,
	directories []string,
	data []byte,
) ([]byte, error) {

	// We just want to create a default bucket
	if err := s.UpsertBucket(bucket, nil); err != nil {
		return nil, err
	}

	object, err := s.repository.GetObject(bucket, name, directories)
	checksum := sha512.Sum512(data)

	switch {
	case err == nil:
		// If the checksum is the same, there is no need to update the object
		if object.checksum != checksum {
			s.fileSystem.UpsertObject(object, data)
		}

	case errors.Is(err, ErrObjectNotFound):
		newObject := NewObject(name, contentType, bucket, directories)
		if err := s.repository.InsertObject(newObject); err != nil {
			return nil, err
		}
		if err := s.fileSystem.UpsertObject(newObject, data); err != nil {
			return nil, err
		}

	default:
		return nil, err
	}

	return checksum[:], nil
}
