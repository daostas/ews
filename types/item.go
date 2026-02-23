package types

type Items struct {
	CalendarItem CalendarItem `xml:"CalendarItem"`
}
type ItemShape struct {
	BaseShape string `xml:"t:BaseShape"`
}

type ItemIds struct {
	ItemId ItemId `xml:"t:ItemId"`
}

type ItemId struct {
	Id        string `xml:"Id,attr"`
	ChangeKey string `xml:"ChangeKey,attr,omitempty"`
}
