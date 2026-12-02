package udb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// DeleteOne deletes a single document matching q.
// Returns true if a document was deleted, or false if no matching document was found.
func DeleteOne[T Document](q bson.D) (bool, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	res, err := db.Collection(zero.CollectionName()).DeleteOne(ctx, q)
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

// DeleteById deletes a single document matching the given _id.
// Returns true if a document was deleted, or false if no matching document was found.
func DeleteById[T Document](id bson.ObjectID) (bool, error) {
	return DeleteOne[T](bson.D{
		{Key: "_id", Value: id},
	})
}

// DeleteMany deletes all documents matching q and returns the number of deleted documents.
func DeleteMany[T Document](q bson.D) (int, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	res, err := db.Collection(zero.CollectionName()).DeleteMany(ctx, q)
	if err != nil {
		return 0, err
	}
	return int(res.DeletedCount), nil
}
