package udb

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type DBModel struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ExpiresAt *time.Time    `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
}

func (m *DBModel) IsNew() bool {
	return m.ID.IsZero()
}

func (m *DBModel) SetID(id bson.ObjectID) {
	m.ID = id
}

func (m *DBModel) GetID() bson.ObjectID {
	return m.ID
}
