package timeutil

import "time"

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

func Today() string { return Now().Format("2006-01-02") }

func FormatTime(t time.Time) string { return InBrasilia(t).Format("15:04") }

func FormatDate(t time.Time) string { return InBrasilia(t).Format("02/01/2006") }

func FormatDateTime(t time.Time) string { return InBrasilia(t).Format("02/01/2006 15:04:05") }
