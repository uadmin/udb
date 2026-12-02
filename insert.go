package udb

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// InsertOne inserts a single document into the collection and populates its ID in place.
func InsertOne[T Document](doc T) (T, error) {
	var zero T
	db, err := GetDB()
	if err != nil {
		return zero, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	res, err := db.Collection(doc.CollectionName()).InsertOne(ctx, doc)
	if err != nil {
		return zero, err
	}

	if oid, ok := res.InsertedID.(bson.ObjectID); ok {
		doc.SetID(oid)
	}

	return doc, nil
}

// InsertMany inserts multiple documents into the collection and populates their IDs in place.
// Returns the empty slice with no error if docs is empty.
func InsertMany[T Document](docs []T) ([]T, error) {
	if len(docs) == 0 {
		return docs, nil
	}

	db, err := GetDB()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()

	// mongo-driver/v2 accepts typed slices directly (no []any conversion needed)
	res, err := db.Collection(docs[0].CollectionName()).InsertMany(ctx, docs)
	if err != nil {
		return nil, err
	}

	for i, id := range res.InsertedIDs {
		if oid, ok := id.(bson.ObjectID); ok && i < len(docs) {
			docs[i].SetID(oid)
		}
	}

	return docs, nil
}
