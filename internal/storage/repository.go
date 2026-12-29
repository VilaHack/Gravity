package storage

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dgraph-io/badger/v4"
)

var (
	ErrBucketNotFound      = errors.New("repository: bucket not found")
	ErrBucketAlreadyExists = errors.New("repository: bucket already exists")
	ErrObjectNotFound      = errors.New("repository: object not found")
	ErrObjectAlreadyExists = errors.New("repository: object already exists")
)

type Repository struct {
	db *badger.DB
}

func NewRepository(database *badger.DB) *Repository {
	return &Repository{
		db: database,
	}
}

func (r *Repository) GetBucket(bucketName string) (Bucket, error) {
	var bucket Bucket

	if err := r.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(bucketKey(bucketName))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrBucketNotFound
			}
			return fmt.Errorf("repository: get bucket %q: %w", bucketName, err)
		}

		return item.Value(func(val []byte) error {
			return json.Unmarshal(val, &bucket)
		})
	}); err != nil {
		return Bucket{}, err
	}

	return bucket, nil
}

func (r *Repository) InsertBucket(bucket Bucket) error {
	value, err := json.Marshal(bucket)
	if err != nil {
		return err
	}

	bucketKey := bucketKey(bucket.Name)

	if err := r.db.View(func(txn *badger.Txn) error {
		_, err := txn.Get(bucketKey)

		if err != nil && !errors.Is(err, badger.ErrKeyNotFound) {
			return fmt.Errorf("repository: insert bucket %s: %w", bucketKey, err)
		}

		if err == nil {
			return ErrBucketAlreadyExists
		}

		return nil
	}); err != nil {
		return err
	}

	return r.db.Update(func(txn *badger.Txn) error {
		err := txn.Set(bucketKey, value)
		if err != nil {
			return fmt.Errorf("repository: insert bucket %s: %w", bucketKey, err)
		}

		return nil
	})
}

func (r *Repository) DeleteBucket(bucketName string) error {

	return nil
}

func (r *Repository) GetObject(
	bucketName, objectName string,
	directories []string,
) (Object, error) {
	var object Object

	if err := r.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(objectKey(bucketName, objectName, directories))
		if err != nil {
			return ErrObjectNotFound
		}

		err = item.Value(func(val []byte) error {
			return json.Unmarshal(val, &object)
		})
		if err != nil {
			return fmt.Errorf("repository: Failed to Unmarshal Item: %v", err)
		}

		return nil
	}); err != nil {
		return Object{}, err
	}

	return object, nil
}

func (r *Repository) InsertObject(object Object) error {
	value, err := json.Marshal(object)
	if err != nil {
		return err
	}

	objectKey := objectKey(object.BucketName, object.Name, object.Directories)

	if err := r.db.View(func(txn *badger.Txn) error {
		_, err := txn.Get(objectKey)
		if err == nil {
			return ErrObjectAlreadyExists
		}
		return nil
	}); err != nil {
		return err
	}

	return r.db.Update(func(txn *badger.Txn) error {
		err := txn.Set(objectKey, value)
		if err != nil {
			return fmt.Errorf("repository: insert object %s: %w", objectKey, err)
		}

		return nil
	})
}

func (r *Repository) DeleteObject(bucketName, objectName string, directories []string) error {
	objectKey := objectKey(bucketName, objectName, directories)

	if err := r.db.View(func(txn *badger.Txn) error {
		_, err := txn.Get(objectKey)
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrBucketNotFound
			}

			return fmt.Errorf("repository: delete object %s: %w", objectKey, err)
		}

		return nil
	}); err != nil {
		return err
	}

	return r.db.Update(func(txn *badger.Txn) error {
		err := txn.Delete(objectKey)
		if err != nil {
			return fmt.Errorf("repository: delete object %s: %w", objectKey, err)
		}

		return nil
	})
}
