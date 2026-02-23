package types

type WorkingHours struct {
	TimeZone           TimeZone        `xml:"TimeZone"`
	WorkingPeriodArray []WorkingPeriod `xml:"WorkingPeriodArray>WorkingPeriod"`
}

type WorkingPeriod struct {
	DayOfWeek          string `xml:"DayOfWeek"`
	StartTimeInMinutes int    `xml:"StartTimeInMinutes"`
	EndTimeInMinutes   int    `xml:"EndTimeInMinutes"`
}
