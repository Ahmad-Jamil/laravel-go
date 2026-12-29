// Package calendar builds the calendar entries that go with an appointment email.
package calendar

import (
	"cmp"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	icsStamp   = "20060102T150405Z"
	isoStamp   = "2006-01-02T15:04:05Z"
	foldLimit  = 75
	newLine    = "\r\n"
	productID  = "-//Appointments//EN"
	googleBase = "https://calendar.google.com/calendar/render?"
	outlookURL = "https://outlook.live.com/calendar/0/deeplink/compose?"
)

// Event is one appointment as a calendar entry. A moved appointment keeps its
// UID and raises Sequence, so the calendar updates the entry instead of adding one.
type Event struct {
	UID      string `json:"uid"`
	Sequence int    `json:"sequence"`
	// Modified is when the event last changed, and stamps it. Without one the stamp is the start.
	Modified    time.Time `json:"modified"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
}

// ICS is the event as an RFC 5545 calendar file, to open or attach to a message.
func (e Event) ICS() []byte {
	var b strings.Builder

	begin(&b, "METHOD:PUBLISH")
	e.write(&b)
	end(&b)

	return []byte(b.String())
}

// Feed is a calendar a person subscribes to, holding every event. Unlike ICS it has no METHOD, because
// it is not a message: the calendar program refreshes it and shows what is in it now.
func Feed(name string, events []Event) []byte {
	var b strings.Builder

	begin(&b, "X-WR-CALNAME:"+escape(name))
	for _, e := range events {
		e.write(&b)
	}
	end(&b)

	return []byte(b.String())
}

func line(b *strings.Builder, s string) {
	b.WriteString(fold(s))
	b.WriteString(newLine)
}

func begin(b *strings.Builder, extra string) {
	line(b, "BEGIN:VCALENDAR")
	line(b, "VERSION:2.0")
	line(b, "PRODID:"+productID)
	line(b, "CALSCALE:GREGORIAN")
	line(b, extra)
}

func end(b *strings.Builder) {
	line(b, "END:VCALENDAR")
}

func (e Event) write(b *strings.Builder) {
	line(b, "BEGIN:VEVENT")
	line(b, "UID:"+e.UID)
	line(b, "SEQUENCE:"+strconv.Itoa(e.Sequence))
	line(b, "DTSTAMP:"+cmp.Or(e.Modified, e.StartsAt).UTC().Format(icsStamp))
	line(b, "DTSTART:"+e.StartsAt.UTC().Format(icsStamp))
	line(b, "DTEND:"+e.EndsAt.UTC().Format(icsStamp))
	line(b, "SUMMARY:"+escape(e.Title))
	if e.Description != "" {
		line(b, "DESCRIPTION:"+escape(e.Description))
	}
	if e.Location != "" {
		line(b, "LOCATION:"+escape(e.Location))
	}
	line(b, "END:VEVENT")
}

// GoogleURL opens the event in Google Calendar, ready to save.
func (e Event) GoogleURL() string {
	q := url.Values{
		"action":   {"TEMPLATE"},
		"text":     {e.Title},
		"dates":    {e.StartsAt.UTC().Format(icsStamp) + "/" + e.EndsAt.UTC().Format(icsStamp)},
		"details":  {e.Description},
		"location": {e.Location},
	}

	return googleBase + q.Encode()
}

// OutlookURL opens the event in Outlook on the web, ready to save.
func (e Event) OutlookURL() string {
	q := url.Values{
		"path":     {"/calendar/action/compose"},
		"rru":      {"addevent"},
		"subject":  {e.Title},
		"startdt":  {e.StartsAt.UTC().Format(isoStamp)},
		"enddt":    {e.EndsAt.UTC().Format(isoStamp)},
		"body":     {e.Description},
		"location": {e.Location},
	}

	return outlookURL + q.Encode()
}

func escape(s string) string {
	s = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`).Replace(s)
	s = strings.ReplaceAll(s, "\r\n", "\n")

	return strings.ReplaceAll(s, "\n", `\n`)
}

// fold breaks a line after 75 octets, never inside a multi-byte character. Each
// continuation starts with one space, which unfolding removes.
func fold(s string) string {
	if len(s) <= foldLimit {
		return s
	}

	var b strings.Builder
	size := 0
	for _, r := range s {
		width := utf8.RuneLen(r)
		if size+width > foldLimit {
			b.WriteString(newLine + " ")
			size = 1
		}

		b.WriteRune(r)
		size += width
	}

	return b.String()
}
