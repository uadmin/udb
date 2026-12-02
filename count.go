package udb

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Count returns the number of documents matching q.
func Count[T Document](q bson.D) (int, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	count, err := db.Collection(zero.CollectionName()).CountDocuments(ctx, q)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

// Exists returns true if at least one document matches q.
func Exists[T Document](q bson.D) (bool, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	opts := options.FindOne().SetProjection(bson.D{{Key: "_id", Value: 1}})
	err = db.Collection(zero.CollectionName()).FindOne(ctx, q, opts).Err()
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ExistsById returns true if a document with the given _id exists.
func ExistsById[T Document](id bson.ObjectID) (bool, error) {
	return Exists[T](bson.D{
		{Key: "_id", Value: id},
	})
}
