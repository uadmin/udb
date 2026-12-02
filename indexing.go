package udb

func SetupIndexes() error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	// TODO: implement the function

	_ = db
	return nil
	// c := db.Collection("d")
	// indexes := c.Indexes()
	// index := indexes[0]
	// index.
}
