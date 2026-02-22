package storage

var lastID string

func GetLastID() string {
	return lastID
}

func SetLastID(id string) {
	lastID = id
}
