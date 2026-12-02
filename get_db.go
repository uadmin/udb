package udb

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	_db                      *mongo.Database
	dbInitMu                 sync.RWMutex
	fallbackConnectionString string
	fallbackDBName           string
)

func GetDB() (*mongo.Database, error) {
	// Fast path: concurrent reads without blocking
	dbInitMu.RLock()
	if _db != nil {
		dbInitMu.RUnlock()
		return _db, nil
	}
	dbInitMu.RUnlock()

	// Slow path: serialize initialization
	dbInitMu.Lock()
	defer dbInitMu.Unlock()

	// Re-check in case another goroutine initialized it while we waited
	if _db != nil {
		return _db, nil
	}

	uri, err := getDBConnectionString()
	if err != nil {
		return nil, err
	}
	dbName, err := getDBName()
	if err != nil {
		return nil, err
	}

	// Note: mongo-driver/v2 Connect no longer takes a context
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, err
	}

	_db = client.Database(dbName)
	return _db, nil
}

func getDBConnectionString() (string, error) {
	uri := os.Getenv("MONGO_URI")
	if uri != "" {
		return uri, nil
	}
	if fallbackConnectionString == "" {
		return "", fmt.Errorf("No MONGO_URI is set and no fallback connection string is set")
	}
	log.Println("DB: No environment values for MONGO_URI, using fallback")
	return fallbackConnectionString, nil
}

func getDBName() (string, error) {
	uri := os.Getenv("MONGO_DB")
	if uri != "" {
		return uri, nil
	}
	if fallbackDBName == "" {
		return "", fmt.Errorf("No MONGO_DB is set and no fallback DBName string is set")
	}
	log.Println("DB: No environment values for MONGO_DB, using fallback")
	return fallbackDBName, nil
}

// BuildConnectionString constructs a standard mongodb:// connection URI.
// If port <= 0, it defaults to 27017.
// If user is empty, authentication is omitted from the URI.
func BuildConnectionString(server string, port int, user string, password string) string {
	if port <= 0 {
		port = 27017
	}

	u := &url.URL{
		Scheme: "mongodb",
		Host:   fmt.Sprintf("%s:%d", server, port),
	}

	if user != "" {
		u.User = url.UserPassword(user, password)
	}

	return u.String()
}

func SetFallbackConnectionString(val string) {
	fallbackConnectionString = val
}

func SetFallbackDBName(val string) {
	fallbackDBName = val
}
