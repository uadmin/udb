package udb

import "go.mongodb.org/mongo-driver/v2/bson"

type Document interface {
	CollectionName() string
	IsNew() bool
	GetID() bson.ObjectID
	SetID(bson.ObjectID)
}
