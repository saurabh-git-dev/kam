package accounts

import (
	"errors"
	"slices"
	"strings"
	"time"

	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// oldZoneNames are names that browsers still give, from before a city was renamed or a zone was merged, and that the
// database only knows by the new name.
var oldZoneNames = map[string]string{
	"Asia/Calcutta": "Asia/Kolkata", "Asia/Katmandu": "Asia/Kathmandu", "Asia/Rangoon": "Asia/Yangon", "Asia/Saigon": "Asia/Ho_Chi_Minh",
	"Asia/Ulan_Bator": "Asia/Ulaanbaatar", "Asia/Dacca": "Asia/Dhaka", "Asia/Thimbu": "Asia/Thimphu", "Asia/Macao": "Asia/Macau",
	"Europe/Kiev": "Europe/Kyiv", "Europe/Uzhgorod": "Europe/Kyiv", "Europe/Zaporozhye": "Europe/Kyiv", "Atlantic/Faeroe": "Atlantic/Faroe",
	"America/Godthab": "America/Nuuk", "America/Buenos_Aires": "America/Argentina/Buenos_Aires", "America/Catamarca": "America/Argentina/Catamarca",
	"America/Cordoba": "America/Argentina/Cordoba", "America/Jujuy": "America/Argentina/Jujuy", "America/Mendoza": "America/Argentina/Mendoza",
	"America/Indianapolis": "America/Indiana/Indianapolis", "America/Louisville": "America/Kentucky/Louisville", "America/Coral_Harbour": "America/Atikokan",
	"Africa/Asmera": "Africa/Asmara", "Pacific/Truk": "Pacific/Chuuk", "Pacific/Ponape": "Pacific/Pohnpei", "Pacific/Enderbury": "Pacific/Kanton",
}

// knownZone gives the name that the database knows for a zone, or "" when there is none that keeps the same time.
func knownZone(name string, known []string) string {
	if name == "" || slices.Contains(known, name) {
		return name
	}
	if newer := oldZoneNames[name]; slices.Contains(known, newer) {
		return newer
	}
	// Another old name: a zone in the same region that has kept the same time for years and will next year too.
	asked, err := time.LoadLocation(name)
	region, _, _ := strings.Cut(name, "/")
	if err != nil {
		return ""
	}
	now := time.Now()
	for _, other := range known {
		if !strings.HasPrefix(other, region+"/") {
			continue
		}
		there, err := time.LoadLocation(other)
		if err != nil {
			continue
		}
		same := true
		for month := -36; month <= 12 && same; month += 3 {
			at := now.AddDate(0, month, 0)
			_, mine := at.In(asked).Zone()
			_, theirs := at.In(there).Zone()
			same = mine == theirs
		}
		if same {
			return other
		}
	}
	return ""
}

// TimeZones lists the zones that people can choose from.
func (s Handlers) TimeZones(c *gin.Context) {
	names, err := s.Queries.TimeZoneNames(c.Request.Context())
	if err != nil {
		base.Problem(c, base.Internal, "The time zones could not be read. Try again.")
		return
	}
	c.Header("Cache-Control", "private, max-age=3600")
	base.List(c, names, "")
}

// SetTimeZone keeps the time zone of the person signed in: an IANA name such as Europe/Berlin, or empty for the
// server's. Reminders and "overdue" follow it. An old name that a browser gives is saved by its new one.
func (s Handlers) SetTimeZone(c *gin.Context) {
	var input SetTimeZoneInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	known, err := s.Queries.TimeZoneNames(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "The time zone could not be saved. Try again.")
		return
	}
	zone := knownZone(strings.TrimSpace(input.TimeZone), known)
	if zone == "" && strings.TrimSpace(input.TimeZone) != "" {
		base.Refuse(c, base.FieldError{Pointer: "#/timeZone", Detail: product.Name + " does not know that time zone. Choose one from the list."})
		return
	}
	saved, err := s.Queries.SetTimeZone(ctx, queries.SetTimeZoneParams{ID: base.Me(c).ID, TimeZone: zone})
	if errors.Is(err, pgx.ErrNoRows) {
		base.Refuse(c, base.FieldError{Pointer: "#/timeZone", Detail: product.Name + " does not know that time zone. Choose one from the list."})
		return
	}
	if err != nil {
		base.Problem(c, base.Internal, "The time zone could not be saved. Try again.")
		return
	}
	c.JSON(200, SetTimeZoneAnswer{TimeZone: saved})
}

// SetTimeZoneInput is what SetTimeZone reads.
type SetTimeZoneInput struct {
	TimeZone string `json:"timeZone,omitempty" check:"max=4000" doc:"An IANA name such as Europe/Berlin, or empty for the server's."`
}

// SetTimeZoneAnswer is the time zone as saved.
type SetTimeZoneAnswer struct {
	TimeZone string `json:"timeZone"`
}
