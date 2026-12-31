package inbox

import (
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// cursorOf is where the page after this entry starts: its time and id, which order the inbox, packed so that clients
// pass it on as it is.
func cursorOf(at time.Time, id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(at.UTC().Format(time.RFC3339Nano) + " " + strconv.FormatInt(id, 10)))
}

func readCursor(cursor string) (pgtype.Timestamptz, *int64, error) {
	if cursor == "" {
		return pgtype.Timestamptz{}, nil, nil
	}
	text, err := base64.RawURLEncoding.DecodeString(cursor)
	when, number, ok := strings.Cut(string(text), " ")
	if err != nil || !ok {
		return pgtype.Timestamptz{}, nil, ErrBadCursor
	}
	at, err := time.Parse(time.RFC3339Nano, when)
	id, bad := strconv.ParseInt(number, 10, 64)
	if err != nil || bad != nil {
		return pgtype.Timestamptz{}, nil, ErrBadCursor
	}
	return pgtype.Timestamptz{Time: at, Valid: true}, &id, nil
}
