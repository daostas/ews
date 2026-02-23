package types

type FreeBusyResponse struct {
	ResponseMessage ResponseMessage `xml:"ResponseMessage"`
	FreeBusyView    FreeBusyView    `xml:"FreeBusyView"`
}
type FreeBusyResponseArray []FreeBusyResponse

type FreeBusyView struct {
	FreeBusyViewType   string          `xml:"FreeBusyViewType"`
	CalendarEventArray []CalendarEvent `xml:"CalendarEventArray>CalendarEvent"`
	WorkingHours       WorkingHours    `xml:"WorkingHours"`
}

type FreeBusyViewOptions struct {
	TimeWindow                      TimeWindow `xml:"t:TimeWindow"`
	MergedFreeBusyIntervalInMinutes int        `xml:"t:MergedFreeBusyIntervalInMinutes"`
	RequestedView                   string     `xml:"t:RequestedView"`
}
