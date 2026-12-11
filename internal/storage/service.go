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

func (s *Service) upsertBucket(bucketName string, allowedMIMETypes []string) (*Bucket, error) {
	bucket, err := s.repository.GetBucket(bucketName)
	if err != nil && !errors.Is(err, ErrBucketNotFound) {
		return nil, err
	}

	if errors.Is(err, ErrBucketNotFound) {
		bucket = NewDefaultBucket(bucketName)
		if allowedMIMETypes != nil {
			bucket.AlloweMIMETypes = allowedMIMETypes
		}

		if err := s.repository.InsertBucket(bucket); err != nil {
			return nil, err
		}

		if err := s.fileSystem.UpsertBucket(bucket.ID); err != nil {
			return nil, err
		}
	}

	return bucket, nil
}

func (s *Service) UpsertBucket(bucketName string, allowedMIMETypes []string)

func (s *Service) UpsertObject(
	bucketName, objectName, contentType string,
	directories []string,
	data []byte,
) ([]byte, error) {

	// We just want to create a default bucket it it doesn't exist
	bucket, err := s.upsertBucket(bucketName, nil)
	if err != nil {
		return nil, err
	}

	object, err := s.repository.GetObject(bucketName, objectName, directories)
	checksum := sha512.Sum512(data)

	switch {
	case err == nil:
		// If the checksum is the same, there is no need to update the object
		if object.checksum != checksum {
			s.fileSystem.UpsertObject(bucket.ID, object.ID, data)
		}

	case errors.Is(err, ErrObjectNotFound):
		newObject := NewObject(objectName, contentType, bucketName, directories)
		if err := s.repository.InsertObject(newObject); err != nil {
			return nil, err
		}
		if err := s.fileSystem.UpsertObject(bucket.ID, newObject.ID, data); err != nil {
			return nil, err
		}

	default:
		return nil, err
	}

	return checksum[:], nil
}

func (s *Service) DownloadObject(bucket, name string, directories []string) ([]byte, error) {
	_, err := s.repository.GetObject(bucket, name, directories)
	if err != nil {
		return nil, err
	}

	// TODO : s.fileSystem.GetObject(object)
	return nil, nil
}
