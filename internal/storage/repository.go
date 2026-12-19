package storage

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/dgraph-io/badger/v4"
)

var (
	ErrBucketNotFound      = errors.New("bucket not found")
	ErrBucketAlreadyExists = errors.New("bucket already exists")
	ErrObjectNotFound      = errors.New("object not found")
	ErrObjectAlreadyExists = errors.New("object already exists")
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

	err := r.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(bucketKey(bucketName))
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				return ErrBucketNotFound
			}
			return fmt.Errorf("get bucket %q: %w", bucketName, err)
		}

		err = item.Value(func(val []byte) error {
			return json.Unmarshal(val, &bucket)
		})

		return err
	})
	if err != nil {
		return Bucket{}, err
	}

	return bucket, nil
}

func (r *Repository) InsertBucket(bucket *Bucket) error {
	value, err := json.Marshal(bucket)
	if err != nil {
		return err
	}

	err = r.db.Update(func(txn *badger.Txn) error {
		err := txn.Set(bucketKey(bucket.Name), value)
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (r *Repository) GetObject(
	bucket, name string,
	directories []string,
) (*Object, error) {
	var object Object

	err := r.db.View(func(txn *badger.Txn) error {
		item, err := txn.Get(objectKey(bucket, name, directories))
		if err != nil {
			return ErrObjectNotFound
		}

		err = item.Value(func(val []byte) error {
			return json.Unmarshal(val, &object)
		})
		if err != nil {
			return fmt.Errorf("[Repository]: Failed to Unmarshal Item: %v", err)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &object, nil
}

func (r *Repository) InsertObject(object *Object) error {
	value, err := json.Marshal(object)
	if err != nil {
		return err
	}

	objectKey := objectKey(object.BucketName, object.Name, object.Directories)

	err = r.db.View(func(txn *badger.Txn) error {
		_, err := txn.Get(objectKey)
		if err == nil {
			return ErrObjectAlreadyExists
		}
		return nil
	})
	if err != nil {
		return err
	}

	err = r.db.Update(func(txn *badger.Txn) error {
		err := txn.Set(objectKey, value)
		if err != nil {
			return err
		}

		return nil
	})

	return err
}
