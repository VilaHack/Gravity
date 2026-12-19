package storage

import (
	"fmt"
	"os"
	"uuid"
)

const (
	FilePermissions = 0600
)

type FileSystem struct {
	rootPath string
}

func NewFileSystem(rootPath string) *FileSystem {
	return &FileSystem{
		rootPath: rootPath,
	}
}

func getObjectPath(objectID uuid.UUID) string {
	idStr := objectID.String()
	return fmt.Sprintf("%s/%s.blob", idStr[0:2], idStr)
}

func getBucketPath(rootPath string, bucketID uuid.UUID) string {
	idStr := bucketID.String()
	return fmt.Sprintf("%s/%s/%s/", rootPath, idStr[0:2], idStr)
}

func createBucketPath(rootPath string, bucketID uuid.UUID) (*string, error) {
	path := getBucketPath(rootPath, bucketID)

	err := os.Mkdir(path, FilePermissions)
	if err != nil {
		return nil, fmt.Errorf("[FileSystem]: failed to create path %s. Err: %v", path, err)
	}

	return &path, nil
}

func createObjectPath(rootPath string, bucketID, objectID uuid.UUID) (*string, error) {
	bucketPath, err := createBucketPath(rootPath, bucketID)
	if err != nil {
		return nil, err
	}

	idStr := objectID.String()
	fullPath := fmt.Sprintf("%s%s", *bucketPath, idStr[0:2])

	err = os.Mkdir(fullPath, FilePermissions)
	if err != nil {
		return nil, fmt.Errorf("[FileSystem]: failed to create path %s. Err: %v", fullPath, err)
	}

	return &fullPath, nil
}

func (fs *FileSystem) UpsertObject(bucketID, objectID uuid.UUID, data []byte) error {
	path, err := createObjectPath(fs.rootPath, bucketID, objectID)
	if err != nil {
		return err
	}

	err = os.WriteFile(fmt.Sprintf("%s/%s.blob", *path, objectID), data, FilePermissions)
	if err != nil {
		return fmt.Errorf(
			"[FileSystem]: failed to upsert object with ID: %s. Err: %v",
			objectID,
			err,
		)
	}

	return nil
}

func (fs *FileSystem) DeleteObject(bucketID, objectID uuid.UUID) error {
	err := os.Remove(getBucketPath(fs.rootPath, bucketID) + getObjectPath(objectID))

	if err != nil {
		return fmt.Errorf(
			"[FileSystem]: failed to delete object with ID: %s. Err: %v",
			objectID,
			err,
		)
	}

	return nil
}

func (fs *FileSystem) GetObject(
	bucketID, objectID uuid.UUID) ([]byte, error) {
	path := getBucketPath(fs.rootPath, bucketID) + getObjectPath(objectID)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (fs *FileSystem) UpsertBucket(bucketID uuid.UUID) error {
	_, err := createBucketPath(fs.rootPath, bucketID)
	if err != nil {
		return err
	}

	return nil
}

func (fs *FileSystem) DeleteBucket(bucketID uuid.UUID) error {
	path := getBucketPath(fs.rootPath, bucketID)
	err := os.RemoveAll(path)
	if err != nil {
		return fmt.Errorf(
			"[FileSystem]: failed to delete bucket with ID: %s. Err: %v",
			bucketID,
			err,
		)
	}

	return nil
}
