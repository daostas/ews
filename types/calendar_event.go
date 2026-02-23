package types

type CalendarEvent struct {
	StartTime            string               `xml:"StartTime"`
	EndTime              string               `xml:"EndTime"`
	BusyType             string               `xml:"BusyType"`
	CalendarEventDetails CalendarEventDetails `xml:"CalendarEventDetails"`
}

type BusyType string

const (

	// Free The time slot associated with the appointment appears as free.
	Free = "Free"

	// Tentative The time slot associated with the appointment appears as tentative.
	Tentative = "Tentative"

	// Busy The time slot associated with the appointment appears as busy.
	Busy = "Busy"

	// OOF The time slot associated with the appointment appears as Out of Office.
	OOF = "OOF"

	// WorkingElsewhere The time slot associated with the appointment appears as working else where.
	WorkingElsewhere = "WorkingElsewhere"

	// NoData No free/busy status is associated with the appointment.
	NoData = "NoData"
)

type CalendarEventDetails struct {
	ID            string `xml:"ID"`
	Subject       string `xml:"Subject"`
	Location      string `xml:"Location"`
	IsMeeting     bool   `xml:"IsMeeting"`
	IsRecurring   bool   `xml:"IsRecurring"`
	IsException   bool   `xml:"IsException"`
	IsReminderSet bool   `xml:"IsReminderSet"`
	IsPrivate     bool   `xml:"IsPrivate"`
}
