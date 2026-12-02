# udb

This is a lightweight MongoDB framework.

Minimum Golang version `1.25.0`

Example:

```
package main

import (
	"log"

	"github.com/uadmin/udb"
)

type TODO struct {
	udb.DBModel `bson:",inline"`
	Description string `json:"description" bson:"description"`
}

func (*TODO) CollectionName() string {
	return "tasks"
}

func main() {
	// For production, set environment variables: MONGO_URI, MONGO_DB
	devConnectionString := "mongodb://admin:secret@localhost:27017"
	udb.SetFallbackConnectionString(devConnectionString)
	devDBName := "test_db"
	udb.SetFallbackDBName(devDBName)

	task, err := udb.InsertOne(&TODO{
		Description: "Write better code example",
	})

	if err != nil {
		log.Fatalf("InsertOne failed: %v", err)
		return
	}

	foundTask, err := udb.FindById[*TODO](task.ID)
	if err != nil {
		log.Fatalf("FindById failed: %v", err)
		return
	}

	log.Println(foundTask.Description)
}
```