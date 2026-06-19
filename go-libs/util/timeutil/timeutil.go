package timeutil

import (
	"time"

	"github.com/aleconstancio/thoth/go-libs/util/brformat"
)

var BrasiliaLocation *time.Location

func init() {
	var err error
	BrasiliaLocation, err = time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		BrasiliaLocation = time.FixedZone("BRT", -3*60*60)
	}
}

func Now() time.Time { return time.Now().In(BrasiliaLocation) }

func InBrasilia(t time.Time) time.Time { return t.In(BrasiliaLocation) }

func Today() string                     { return brformat.Today() }
func FormatTime(t time.Time) string     { return brformat.FormatTime(t) }
func FormatDate(t time.Time) string     { return brformat.FormatDate(t) }
func FormatDateTime(t time.Time) string { return brformat.FormatDateTime(t) }
