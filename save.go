package udb

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func Save[T Document](doc T) (T, error) {
	if doc.IsNew() {
		return InsertOne(doc)
	}
	return ReplaceOne(doc)
}

func ReplaceOne[T Document](doc T) (T, error) {
	var zero T
	if doc.IsNew() {
		return zero, fmt.Errorf("cannot replace document with zero ID")
	}

	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	db, err := GetDB()
	if err != nil {
		return zero, err
	}

	coll := db.Collection(doc.CollectionName())
	filter := bson.D{{Key: "_id", Value: doc.GetID()}}

	res, err := coll.ReplaceOne(ctx, filter, doc)
	if err != nil {
		return zero, err
	}
	if res.MatchedCount == 0 {
		return zero, mongo.ErrNoDocuments
	}

	return doc, nil
}
