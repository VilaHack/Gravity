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

type UpsertBucketInput struct {
	BucketName       string
	MaxSize          uint32 // size in bytes
	MaxFileSize      uint32 // size in bytes
	AllowedMIMETypes []string
}

type UpsertBucketResult struct {
	Bucket     Bucket
	WasCreated bool
}

func (s *Service) upsertBucket(input UpsertBucketInput) (UpsertBucketResult, error) {
	bucket, err := s.repository.GetBucket(input.BucketName)
	if err != nil && !errors.Is(err, ErrBucketNotFound) {
		return UpsertBucketResult{}, err
	}

	if errors.Is(err, ErrBucketNotFound) {
		newBucket := NewDefaultBucket(input.BucketName)
		if input.AllowedMIMETypes != nil {
			newBucket.AllowedMIMETypes = input.AllowedMIMETypes
		}

		if err := s.fileSystem.UpsertBucket(newBucket.ID); err != nil {
			return UpsertBucketResult{}, err
		}
		if err := s.repository.InsertBucket(newBucket); err != nil {
			return UpsertBucketResult{}, err
		}

		return UpsertBucketResult{
			Bucket:     *newBucket,
			WasCreated: true,
		}, nil
	}

	return UpsertBucketResult{
		Bucket:     bucket,
		WasCreated: false,
	}, nil
}

func (s *Service) UpsertBucket(bucketName string, allowedMIMETypes []string) {

}

type UpsertObjectInput struct {
	BucketName  string
	ObjectName  string
	ContentType string
	Directories []string
	Data        []byte
}

type UpsertObjectResult struct {
	Checksum      [sha512.Size]byte
	BucketCreated bool
}

func (s *Service) UpsertObject(input UpsertObjectInput) (UpsertObjectResult, error) {

	// We just want to create a default bucket it it doesn't exist
	bucketResult, err := s.upsertBucket(UpsertBucketInput{BucketName: input.BucketName})
	if err != nil {
		return UpsertObjectResult{}, err
	}

	object, err := s.repository.GetObject(
		input.BucketName,
		input.ObjectName,
		input.Directories,
	)
	checksum := sha512.Sum512(input.Data)

	switch {
	case err == nil:
		// If the checksum is the same, there is no need to update the object
		if object.checksum != checksum {
			if err := s.fileSystem.UpsertObject(
				bucketResult.Bucket.ID,
				object.ID,
				input.Data,
			); err != nil {
				return UpsertObjectResult{}, err
			}
		}

	case errors.Is(err, ErrObjectNotFound):
		newObject := NewObject(
			input.ObjectName,
			input.ContentType,
			input.BucketName,
			input.Directories,
		)
		if err := s.fileSystem.UpsertObject(
			bucketResult.Bucket.ID,
			newObject.ID,
			input.Data,
		); err != nil {
			return UpsertObjectResult{}, err
		}
		if err := s.repository.InsertObject(newObject); err != nil {
			return UpsertObjectResult{}, err
		}

	default:
		return UpsertObjectResult{}, err
	}

	return UpsertObjectResult{
		Checksum:      checksum,
		BucketCreated: bucketResult.WasCreated,
	}, nil
}

func (s *Service) DownloadObject(bucket, name string, directories []string) ([]byte, error) {
	_, err := s.repository.GetObject(bucket, name, directories)
	if err != nil {
		return nil, err
	}

	// TODO : s.fileSystem.GetObject(object)
	return nil, nil
}
