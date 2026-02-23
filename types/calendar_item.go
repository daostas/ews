package types

type CalendarItem struct {
	ItemId                       ItemId          `xml:"ItemId"`
	ParentFolderId               ItemId          `xml:"ParentFolderId"`
	ItemClass                    string          `xml:"ItemClass"`
	Subject                      string          `xml:"Subject"`
	Sensitivity                  string          `xml:"Sensitivity"`
	Body                         BodyContent     `xml:"Body"`
	DateTimeReceived             string          `xml:"DateTimeReceived"`
	Size                         int             `xml:"Size"`
	Importance                   string          `xml:"Importance"`
	IsSubmitted                  bool            `xml:"IsSubmitted"`
	IsDraft                      bool            `xml:"IsDraft"`
	IsFromMe                     bool            `xml:"IsFromMe"`
	IsResend                     bool            `xml:"IsResend"`
	IsUnmodified                 bool            `xml:"IsUnmodified"`
	DateTimeSent                 string          `xml:"DateTimeSent"`
	DateTimeCreated              string          `xml:"DateTimeCreated"`
	ResponseObjects              ResponseObjects `xml:"ResponseObjects"`
	ReminderDueBy                string          `xml:"ReminderDueBy"`
	ReminderIsSet                bool            `xml:"ReminderIsSet"`
	ReminderNextTime             string          `xml:"ReminderNextTime"`
	ReminderMinutesBeforeStart   int             `xml:"ReminderMinutesBeforeStart"`
	DisplayCc                    string          `xml:"DisplayCc"`
	DisplayTo                    string          `xml:"DisplayTo"`
	HasAttachments               bool            `xml:"HasAttachments"`
	Culture                      string          `xml:"Culture"`
	EffectiveRights              EffectiveRights `xml:"EffectiveRights"`
	LastModifiedName             string          `xml:"LastModifiedName"`
	LastModifiedTime             string          `xml:"LastModifiedTime"`
	IsAssociated                 bool            `xml:"IsAssociated"`
	WebClientReadFormQueryString string          `xml:"WebClientReadFormQueryString"`
	ConversationId               SimpleId        `xml:"ConversationId"`
	Flag                         Flag            `xml:"Flag"`
	InstanceKey                  string          `xml:"InstanceKey"`
	EntityExtractionResult       string          `xml:"EntityExtractionResult"`
	UID                          string          `xml:"UID"`
	DateTimeStamp                string          `xml:"DateTimeStamp"`
	Start                        string          `xml:"Start"`
	End                          string          `xml:"End"`
	IsAllDayEvent                bool            `xml:"IsAllDayEvent"`
	LegacyFreeBusyStatus         string          `xml:"LegacyFreeBusyStatus"`
	Location                     string          `xml:"Location"`
	IsMeeting                    bool            `xml:"IsMeeting"`
	IsCancelled                  bool            `xml:"IsCancelled"`
	IsRecurring                  bool            `xml:"IsRecurring"`
	MeetingRequestWasSent        bool            `xml:"MeetingRequestWasSent"`
	IsResponseRequested          bool            `xml:"IsResponseRequested"`
	CalendarItemType             string          `xml:"CalendarItemType"`
	MyResponseType               string          `xml:"MyResponseType"`
	Organizer                    Organizer       `xml:"Organizer"`
	RequiredAttendees            []Attendee      `xml:"RequiredAttendees>Attendee"`
	OptionalAttendees            []Attendee      `xml:"OptionalAttendees>Attendee"`
	Duration                     string          `xml:"Duration"`
	TimeZone                     string          `xml:"TimeZone"`
	AppointmentSequenceNumber    int             `xml:"AppointmentSequenceNumber"`
	AppointmentState             int             `xml:"AppointmentState"`
	IsOnlineMeeting              bool            `xml:"IsOnlineMeeting"`
	StartWallClock               string          `xml:"StartWallClock"`
	EndWallClock                 string          `xml:"EndWallClock"`
	StartTimeZoneId              string          `xml:"StartTimeZoneId"`
	EndTimeZoneId                string          `xml:"EndTimeZoneId"`
	IntendedFreeBusyStatus       string          `xml:"IntendedFreeBusyStatus"`
	IsOrganizer                  bool            `xml:"IsOrganizer"`
}
type BodyContent struct {
	BodyType    string `xml:"BodyType,attr,omitempty"`
	IsTruncated bool   `xml:"IsTruncated,attr,omitempty"`
	Content     string `xml:",chardata"`
}

type ResponseObjects struct {
	CancelCalendarItem string `xml:"CancelCalendarItem"`
	ReplyToItem        string `xml:"ReplyToItem"`
	ReplyAllToItem     string `xml:"ReplyAllToItem"`
	ForwardItem        string `xml:"ForwardItem"`
}

type EffectiveRights struct {
	CreateAssociated bool `xml:"CreateAssociated"`
	CreateContents   bool `xml:"CreateContents"`
	CreateHierarchy  bool `xml:"CreateHierarchy"`
	Delete           bool `xml:"Delete"`
	Modify           bool `xml:"Modify"`
	Read             bool `xml:"Read"`
	ViewPrivateItems bool `xml:"ViewPrivateItems"`
}

type SimpleId struct {
	Id string `xml:"Id,attr"`
}

type Flag struct {
	FlagStatus string `xml:"FlagStatus"`
}

type Organizer struct {
	Mailbox Mailbox `xml:"Mailbox"`
}

type Attendee struct {
	Mailbox          Mailbox `xml:"Mailbox,omitempty"`
	ResponseType     string  `xml:"ResponseType,omitempty"`
	LastResponseTime string  `xml:"LastResponseTime,omitempty"`
}
