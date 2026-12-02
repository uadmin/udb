package udb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var defaultTimeout = 10 * time.Second

// FindOne queries the collection for a single document matching q.
// Returns nil and mongo.ErrNoDocuments if no matching document is found.
func FindOne[T Document](q bson.D) (T, error) {
	var doc T
	db, err := GetDB()
	if err != nil {
		return doc, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	err = db.Collection(doc.CollectionName()).FindOne(ctx, q).Decode(&doc)
	if err != nil {
		return doc, err
	}
	return doc, nil
}

// FindById queries the collection for a single document matching the given _id.
// Returns nil and mongo.ErrNoDocuments if no matching document is found.
func FindById[T Document](id bson.ObjectID) (T, error) {
	return FindOne[T](bson.D{
		{Key: "_id", Value: id},
	})
}

// FindPaged queries the collection for documents matching q with optional sorting and pagination.
//
// Ignore values:
//   - orderBy: empty string ("") skips sorting (asc is ignored).
//   - limit:   <= 0 disables the limit and returns all matching documents.
//   - offset:  <= 0 skips the offset and starts from the first document.
func FindPaged[T Document](q bson.D, orderBy string, asc bool, limit int, offset int) ([]T, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	opts := options.Find()
	if orderBy != "" {
		dir := -1
		if asc {
			dir = 1
		}
		opts.SetSort(bson.D{{Key: orderBy, Value: dir}})
	}
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	if offset > 0 {
		opts.SetSkip(int64(offset))
	}

	cursor, err := db.Collection(zero.CollectionName()).Find(ctx, q, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	results := make([]T, 0)
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return results, nil
}

// Find queries the collection for all documents matching q without sorting or pagination.
func Find[T Document](q bson.D) ([]T, error) {
	return FindPaged[T](q, "", true, 0, 0)
}
