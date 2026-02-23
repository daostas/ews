package types

import "encoding/xml"

type RequestEnvelope struct {
	XMLName   xml.Name `xml:"soap:Envelope"`
	XmlnsSoap string   `xml:"xmlns:soap,attr"`
	XmlnsT    string   `xml:"xmlns:t,attr"`
	XmlnsM    string   `xml:"xmlns:m,attr"`
	XmlnsXsi  string   `xml:"xmlns:xsi,attr"`
}

var DefaultRequestEnvelope = RequestEnvelope{
	XmlnsSoap: "http://schemas.xmlsoap.org/soap/envelope/",
	XmlnsT:    "http://schemas.microsoft.com/exchange/services/2006/types",
	XmlnsM:    "http://schemas.microsoft.com/exchange/services/2006/messages",
	XmlnsXsi:  "http://www.w3.org/2001/XMLSchema-instance",
}

type ResponseEnvelope struct {
	XMLName xml.Name `xml:"Envelope"`
}
