package brformat

import (
	"regexp"
	"time"
)

var CNJRegex = regexp.MustCompile(`\d{7}-\d{2}\.\d{4}\.\d\.\d{2}\.\d{4}`)

func ExtractCNJ(text string) string {
	if match := CNJRegex.FindString(text); match != "" {
		return match
	}
	return ""
}

const (
	DateShort     = "02/01/2006"
	DateLong      = "02 de January de 2006"
	DateTime      = "02/01/2006 15:04:05"
	DateISO       = "2006-01-02"
	TimeShort     = "15:04"
)

var DaysOfWeek = map[string]string{
	"Monday": "segunda-feira", "Tuesday": "terça-feira",
	"Wednesday": "quarta-feira", "Thursday": "quinta-feira",
	"Friday": "sexta-feira", "Saturday": "sábado", "Sunday": "domingo",
}

var brLocation *time.Location

func init() {
	var err error
	brLocation, err = time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		brLocation = time.FixedZone("BRT", -3*60*60)
	}
}

func FormatDate(t time.Time) string {
	return t.In(brLocation).Format(DateShort)
}

func FormatDateTime(t time.Time) string {
	return t.In(brLocation).Format(DateTime)
}

func FormatTime(t time.Time) string {
	return t.In(brLocation).Format(TimeShort)
}

func Today() string {
	return time.Now().In(brLocation).Format(DateISO)
}

var Months = map[string]string{
	"January": "janeiro", "February": "fevereiro", "March": "março",
	"April": "abril", "May": "maio", "June": "junho",
	"July": "julho", "August": "agosto", "September": "setembro",
	"October": "outubro", "November": "novembro", "December": "dezembro",
}
