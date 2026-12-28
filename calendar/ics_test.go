package calendar_test

import (
	"strings"
	"testing"
	"time"

	"app/calendar"
)

func sample() calendar.Event {
	return calendar.Event{
		UID:         "appointment-7@example.test",
		Title:       "Haircut; Sara, \"Studio\"",
		Description: "Line one\nLine two \\ back",
		Location:    "Ermou 1, Athens",
		StartsAt:    time.Date(2027, 3, 8, 9, 0, 0, 0, time.FixedZone("EET", 2*3600)),
		EndsAt:      time.Date(2027, 3, 8, 9, 30, 0, 0, time.FixedZone("EET", 2*3600)),
	}
}

func TestICSUsesCRLFAndUTC(t *testing.T) {
	out := string(sample().ICS())

	for _, want := range []string{"BEGIN:VCALENDAR\r\n", "DTSTART:20270308T070000Z\r\n", "DTEND:20270308T073000Z\r\n", "UID:appointment-7@example.test\r\n", "END:VCALENDAR\r\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(strings.ReplaceAll(out, "\r\n", ""), "\n") {
		t.Error("bare LF found")
	}
}

func TestICSEscapesSpecialCharacters(t *testing.T) {
	out := string(sample().ICS())

	if !strings.Contains(out, `SUMMARY:Haircut\; Sara\, "Studio"`) {
		t.Errorf("summary not escaped:\n%s", out)
	}
	if !strings.Contains(out, `DESCRIPTION:Line one\nLine two \\ back`) {
		t.Errorf("description not escaped:\n%s", out)
	}
}

func TestICSFoldsLongLinesWithoutSplittingRunes(t *testing.T) {
	e := sample()
	e.Description = strings.Repeat("مرحبا", 60)
	out := string(e.ICS())

	for _, line := range strings.Split(out, "\r\n") {
		if len(line) > 75 {
			t.Errorf("line of %d octets: %q", len(line), line)
		}
	}

	unfolded := strings.ReplaceAll(out, "\r\n ", "")
	if !strings.Contains(unfolded, "DESCRIPTION:"+e.Description) {
		t.Error("description changed by folding")
	}
}

func TestSequenceRaisesUnderTheSameUID(t *testing.T) {
	e := sample()
	e.Sequence = 2

	if !strings.Contains(string(e.ICS()), "SEQUENCE:2\r\n") {
		t.Error("sequence missing")
	}
}

func TestURLsEncodeTitleAndTimes(t *testing.T) {
	e := sample()

	google := e.GoogleURL()
	if !strings.HasPrefix(google, "https://calendar.google.com/calendar/render?") ||
		!strings.Contains(google, "dates=20270308T070000Z%2F20270308T073000Z") ||
		!strings.Contains(google, "text=Haircut%3B+Sara") {
		t.Errorf("google url = %s", google)
	}

	outlook := e.OutlookURL()
	if !strings.HasPrefix(outlook, "https://outlook.live.com/calendar/0/deeplink/compose?") ||
		!strings.Contains(outlook, "startdt=2027-03-08T07%3A00%3A00Z") {
		t.Errorf("outlook url = %s", outlook)
	}
}

func TestFeedHoldsEveryEventUnderOneCalendar(t *testing.T) {
	second := sample()
	second.UID = "appointment-2@example.test"

	feed := string(calendar.Feed("Athens Plumbing", []calendar.Event{sample(), second}))

	for _, want := range []string{"BEGIN:VCALENDAR\r\n", "X-WR-CALNAME:Athens Plumbing\r\n", "UID:appointment-2@example.test\r\n", "END:VCALENDAR\r\n"} {
		if !strings.Contains(feed, want) {
			t.Errorf("feed lacks %q:\n%s", want, feed)
		}
	}
	if got := strings.Count(feed, "BEGIN:VEVENT"); got != 2 {
		t.Errorf("events = %d, want 2", got)
	}
	if got := strings.Count(feed, "BEGIN:VCALENDAR"); got != 1 {
		t.Errorf("calendars = %d, want 1", got)
	}
	if strings.Contains(feed, "METHOD:") {
		t.Error("a subscribed feed is not a message: it must not carry a METHOD")
	}
}

func TestAnEmptyFeedIsStillACalendar(t *testing.T) {
	feed := string(calendar.Feed("Nobody", nil))

	if !strings.HasPrefix(feed, "BEGIN:VCALENDAR\r\n") || !strings.HasSuffix(feed, "END:VCALENDAR\r\n") {
		t.Errorf("feed = %q", feed)
	}
}

func TestDTSTAMPIsWhenTheEventWasLastChanged(t *testing.T) {
	e := sample()
	e.Modified = time.Date(2027, 3, 2, 10, 15, 30, 0, time.UTC)

	out := string(e.ICS())

	if !strings.Contains(out, "DTSTAMP:20270302T101530Z\r\n") || !strings.Contains(out, "DTSTART:20270308T070000Z\r\n") {
		t.Errorf("stamp and start are mixed up:\n%s", out)
	}
}
