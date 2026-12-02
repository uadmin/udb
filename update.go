package udb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// UpdateOneRaw updates a single document matching q using raw MongoDB update operators (e.g., $set, $inc, $push)
// and returns the updated document. Never inserts a new document.
// Returns nil and mongo.ErrNoDocuments if no matching document is found.
func UpdateOneRaw[T Document](q bson.D, update bson.M) (T, error) {
	var doc T
	db, err := GetDB()
	if err != nil {
		return doc, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	opts := options.FindOneAndUpdate().
		SetReturnDocument(options.After).
		SetUpsert(false)

	err = db.Collection(doc.CollectionName()).FindOneAndUpdate(ctx, q, update, opts).Decode(&doc)
	if err != nil {
		return doc, err
	}
	return doc, nil
}

// UpdateOne updates a single document matching q by wrapping update in $set
// and returns the updated document. Never inserts a new document.
// Returns nil and mongo.ErrNoDocuments if no matching document is found.
func UpdateOne[T Document](q bson.D, update bson.M) (T, error) {
	return UpdateOneRaw[T](q, bson.M{"$set": update})
}

// UpdateById updates a single document matching the given _id by wrapping update in $set
// and returns the updated document. Never inserts a new document.
// Returns nil and mongo.ErrNoDocuments if no matching document is found.
func UpdateById[T Document](id bson.ObjectID, update bson.M) (T, error) {
	return UpdateOne[T](bson.D{
		{Key: "_id", Value: id},
	}, update)
}

// UpdateManyRaw updates all documents matching q using raw MongoDB update operators (e.g., $set, $inc, $push).
// Never inserts new documents. Returns the number of modified documents.
func UpdateManyRaw[T Document](q bson.D, update bson.M) (int, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	res, err := db.Collection(zero.CollectionName()).UpdateMany(ctx, q, update)
	if err != nil {
		return 0, err
	}
	return int(res.ModifiedCount), nil
}

// UpdateMany updates all documents matching q by wrapping update in $set.
// Never inserts new documents. Returns the number of modified documents.
func UpdateMany[T Document](q bson.D, update bson.M) (int, error) {
	return UpdateManyRaw[T](q, bson.M{"$set": update})
}
