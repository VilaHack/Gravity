package storage

import (
	"fmt"
	"os"
	"uuid"
)

const (
	FilePermissions = 0600
	DirPermissions  = 0700
)

type FileSystem struct {
	rootPath string
}

func NewFileSystem(rootPath string) *FileSystem {
	return &FileSystem{
		rootPath: rootPath,
	}
}

func (fs *FileSystem) UpsertObject(bucketID, objectID uuid.UUID, data []byte) error {
	path := fmt.Sprintf("%s/%s/%s/%s", fs.rootPath, bucketID[:2], bucketID, objectID[:2])

	err := os.MkdirAll(path, DirPermissions)
	if err != nil {
		return fmt.Errorf("filesystem: failed to create bucket path %s: %w", path, err)
	}

	err = os.WriteFile(fmt.Sprintf("%s/%s.blob", path, objectID), data, FilePermissions)
	if err != nil {
		return fmt.Errorf(
			"filesystem: failed to upsert object with ID: %s. Err: %w",
			objectID,
			err,
		)
	}

	return nil
}

func (fs *FileSystem) DeleteObject(bucketID, objectID uuid.UUID) error {
	path := fmt.Sprintf(
		"%s/%s/%s/%s/%s.blob",
		fs.rootPath,
		bucketID[:2],
		bucketID,
		objectID[:2],
		objectID,
	)
	err := os.Remove(path)

	if err != nil {
		return fmt.Errorf(
			"filesystem: failed to delete object with path: %s, %w",
			path,
			err,
		)
	}

	return nil
}

func (fs *FileSystem) GetObject(
	bucketID, objectID uuid.UUID) ([]byte, error) {
	path := fmt.Sprintf(
		"%s/%s/%s/%s/%s.blob",
		fs.rootPath,
		bucketID[:2],
		bucketID,
		objectID[:2],
		objectID,
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (fs *FileSystem) UpsertBucket(bucketID uuid.UUID) error {
	path := fmt.Sprintf("%s/%s/%s", fs.rootPath, bucketID[:2], bucketID)

	err := os.MkdirAll(path, DirPermissions)
	if err != nil {
		return fmt.Errorf("filesystem: failed to create bucket path %s: %w", path, err)
	}

	return nil
}

func (fs *FileSystem) DeleteBucket(bucketID uuid.UUID) error {
	path := fmt.Sprintf("%s/%s/%s", fs.rootPath, bucketID[:2], bucketID)
	err := os.RemoveAll(path)
	if err != nil {
		return fmt.Errorf(
			"filesystem: failed to delete bucket with ID: %s. Err: %w",
			bucketID,
			err,
		)
	}

	return nil
}
