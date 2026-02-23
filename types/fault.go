package types

import "encoding/xml"

type Fault struct {
	FaultCode   FaultCode `xml:"faultcode"`
	FaultString string    `xml:"faultstring"`
	Detail      Detail    `xml:"detail"`
}

type FaultCode struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

type Detail struct {
	ResponseCode string `xml:"ResponseCode"`
	Message      string `xml:"Message"`
}
