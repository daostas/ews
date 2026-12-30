package ews

type ResponseMessage struct {
	ResponseClass      string     `xml:"ResponseClass,attr"`
	ResponseCode       string     `xml:"ResponseCode"`
	MessageText        string     `xml:"MessageText,omitempty"`
	MessageXml         MessageXml `xml:"MessageXml,omitempty"`
	DescriptiveLinkKey int        `xml:"DescriptiveLinkKey,omitempty"`
}

type MessageXml struct {
	FieldURI FieldURI `xml:"FieldURI,omitempty"`
}
