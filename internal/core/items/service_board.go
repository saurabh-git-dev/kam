package items

import (
	"regexp"

	"github.com/google/uuid"
)

func ValidBulkIDs(ids []uuid.UUID) bool {
	if len(ids) == 0 {
		return false
	}
	unique := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || unique[id] {
			return false
		}
		unique[id] = true
	}
	return true
}

var ProjectKey = regexp.MustCompile("^[A-Z]{2,6}$")
