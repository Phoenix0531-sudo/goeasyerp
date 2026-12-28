package tables

import (
	"testing"
	"time"

	"github.com/hansjlachmann/goeasyerp/backend/foundation/types"
	gtables "github.com/hansjlachmann/goeasyerp/backend/generated/tables"
)

// A user works while active and until Expires At (blank: never)
func TestUserCanWork(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name    string
		active  bool
		expires time.Time
		want    bool
	}{
		{"active, no expiry", true, time.Time{}, true},
		{"inactive", false, time.Time{}, false},
		{"expires later", true, now.Add(time.Hour), true},
		{"expired", true, now.Add(-time.Second), false},
		{"inactive, expires later", false, now.Add(time.Hour), false},
	}
	for _, c := range cases {
		user := gtables.User{Active: c.active}
		if !c.expires.IsZero() {
			user.Expires_at = types.NewDateTimeFromTime(c.expires)
		}
		if got := UserCanWork(&user); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
