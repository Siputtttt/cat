package config

import (
	"time"
	_ "time/tzdata"
)

const TimezoneName = "Asia/Jakarta"

var jakartaLoc = loadJakartaLocation()

func loadJakartaLocation() *time.Location {
	loc, err := time.LoadLocation(TimezoneName)
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// JakartaLocation returns the Asia/Jakarta (WIB, UTC+7) timezone location.
func JakartaLocation() *time.Location {
	return jakartaLoc
}

// Now returns the current time in Asia/Jakarta (WIB, UTC+7).
func Now() time.Time {
	return time.Now().In(jakartaLoc)
}
