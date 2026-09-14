package timeutil

import "time"

// BrasiliaLocation is the America/Sao_Paulo timezone.
var BrasiliaLocation *time.Location

func init() {
	var err error
	BrasiliaLocation, err = time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		BrasiliaLocation = time.FixedZone("BRT", -3*60*60)
	}
}

// Now returns the current time in Brasilia timezone.
func Now() time.Time { return time.Now().In(BrasiliaLocation) }

// InBrasilia converts a time to Brasilia timezone.
func InBrasilia(t time.Time) time.Time { return t.In(BrasiliaLocation) }
