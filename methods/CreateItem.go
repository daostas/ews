package methods

import (
	"fmt"

	"github.com/daostas/ews/types"
)

type CreateItemReq struct {
	types.RequestEnvelope

	Header types.RequestHeader   `xml:"soap:Header"`
	Body   CreateItemRequestBody `xml:"soap:Body"`
}
type CreateItemRequestBody struct {
	CreateItem CreateItemRequest `xml:"m:CreateItem"`
}

type CreateItemRequest struct {
	MessageDisposition     string          `xml:"MessageDisposition,attr,omitempty"`
	SendMeetingInvitations string          `xml:"SendMeetingInvitations,attr,omitempty"`
	Items                  CreateItemItems `xml:"m:Items"`
}

type CreateItemItems struct {
	Message      *Message                `xml:"t:Message,omitempty"`
	CalendarItem *CreateItemCalendarItem `xml:"t:CalendarItem,omitempty"`
}

type Message struct {
	Subject      string                     `xml:"t:Subject"`
	Body         types.BodyContent          `xml:"t:Body"`
	Importance   Importance                 `xml:"t:Importance"`
	ToRecipients []CreateItemMailboxWrapper `xml:"t:ToRecipients>t:Mailbox"`
	From         *CreateItemMailboxWrapper  `xml:"t:From>t:Mailbox,omitempty"`
}

type Importance string

const (
	Low    Importance = "Low"
	Normal Importance = "Normal"
	High   Importance = "High"
)

type CreateItemMailboxWrapper struct {
	EmailAddress string `xml:"t:EmailAddress"`
}
type CreateItemCalendarItem struct {
	Subject           string              `xml:"t:Subject"`
	Start             string              `xml:"t:Start"`
	End               string              `xml:"t:End"`
	Location          string              `xml:"t:Location"`
	Body              types.BodyContent   `xml:"t:Body,omitempty"`
	RequiredAttendees CreateItemAttendees `xml:"t:RequiredAttendees,omitempty"`
	OptionalAttendees CreateItemAttendees `xml:"t:OptionalAttendees,omitempty"`
}

type CreateItemAttendees struct {
	Attendees []CreateItemAttendee `xml:"t:Attendee"`
}

type CreateItemAttendee struct {
	Mailbox          CreateItemMailbox `xml:"t:Mailbox,omitempty"`
	ResponseType     string            `xml:"t:ResponseType,omitempty"`
	LastResponseTime string            `xml:"t:LastResponseTime,omitempty"`
}

type CreateItemMailbox struct {
	Name         string `xml:"t:Name,omitempty"`
	EmailAddress string `xml:"t:EmailAddress,omitempty"`
	RoutingType  string `xml:"t:RoutingType,omitempty"`
	MailboxType  string `xml:"t:MailboxType,omitempty"`
}
type CreateItemRes struct {
	types.ResponseEnvelope
	Header types.ResponseHeader   `xml:"Header"`
	Body   CreateItemResponseBody `xml:"Body"`
}
type CreateItemResponseBody struct {
	Fault              *types.Fault       `xml:"Fault,omitempty"`
	CreateItemResponse CreateItemResponse `xml:"CreateItemResponse"`
}

type CreateItemResponse struct {
	ResponseMessages CreateItemResponseMessages `xml:"ResponseMessages"`
}

type CreateItemResponseMessages struct {
	CreateItemResponseMessage CreateItemResponseMessage `xml:"CreateItemResponseMessage"`
}

type CreateItemResponseMessage struct {
	types.ResponseMessage
	Items types.Items `xml:"Items"`
}

func (s Server) newCreateCalendarItemReq(subject, start, end, location, body string, requiredAttendeeAddresses, optionalAttendeeAddresses []string) CreateItemReq {
	var required CreateItemAttendees
	var optional CreateItemAttendees

	for _, v := range requiredAttendeeAddresses {
		if required.Attendees == nil {
			required.Attendees = make([]CreateItemAttendee, 0)
		}
		required.Attendees = append(required.Attendees, CreateItemAttendee{
			Mailbox: CreateItemMailbox{
				EmailAddress: v,
			},
		})
	}

	for _, v := range optionalAttendeeAddresses {
		if optional.Attendees == nil {
			optional.Attendees = make([]CreateItemAttendee, 0)
		}
		optional.Attendees = append(optional.Attendees, CreateItemAttendee{
			Mailbox: CreateItemMailbox{
				EmailAddress: v,
			},
		})
	}

	return CreateItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: CreateItemRequestBody{
			CreateItem: CreateItemRequest{
				MessageDisposition:     "SaveOnly",
				SendMeetingInvitations: "SendToAllAndSaveCopy",
				Items: CreateItemItems{
					CalendarItem: &CreateItemCalendarItem{
						Subject:  subject,
						Start:    start,
						End:      end,
						Location: location,
						Body: types.BodyContent{
							BodyType:    "HTML",
							IsTruncated: false,
							Content:     body,
						},
						RequiredAttendees: required,
						OptionalAttendees: optional,
					},
				},
			},
		},
	}
}

func (s Server) newCreateMessageItemReq(subject, body string, recipients []string, importance Importance) CreateItemReq {
	var toRecipients []CreateItemMailboxWrapper

	for _, v := range recipients {
		toRecipients = append(toRecipients, CreateItemMailboxWrapper{
			EmailAddress: v,
		})
	}

	return CreateItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: CreateItemRequestBody{
			CreateItem: CreateItemRequest{
				MessageDisposition: "SendAndSaveCopy",
				Items: CreateItemItems{
					Message: &Message{
						Subject: subject,
						Body: types.BodyContent{
							BodyType:    "HTML",
							IsTruncated: false,
							Content:     body,
						},
						Importance:   importance,
						ToRecipients: toRecipients,
						From:         nil,
					},
				},
			},
		},
	}
}

func (s Server) CreateCalendarItem(subject, start, end, location, body string, requiredAttendeeAddresses, optionalAttendeeAddresses []string) (resBody CreateItemResponseBody, err error) {
	var res CreateItemRes
	err = s.Call("CreateItem", s.newCreateCalendarItemReq(subject, start, end, location, body, requiredAttendeeAddresses, optionalAttendeeAddresses), &res)
	if err != nil {
		return
	} else {
		if r := res.Body.Fault; r != nil {
			if r.Detail.Message == "" {
				err = fmt.Errorf("%s %s", r.FaultCode, r.FaultString)
			} else {
				err = fmt.Errorf("%s %s", r.Detail.ResponseCode, r.Detail.Message)
			}
			return
		}

		r := res.Body.CreateItemResponse.ResponseMessages.CreateItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
		} else {
			resBody = res.Body
		}
		return
	}
}

func (s Server) CreateMessageItem(subject, body string, recipients []string, importance Importance) (resBody CreateItemResponseBody, err error) {
	var res CreateItemRes
	err = s.Call("CreateItem", s.newCreateMessageItemReq(subject, body, recipients, importance), &res)
	if err != nil {
		return
	} else {
		if r := res.Body.Fault; r != nil {
			if r.Detail.Message == "" {
				err = fmt.Errorf("%s %s", r.FaultCode, r.FaultString)
			} else {
				err = fmt.Errorf("%s %s", r.Detail.ResponseCode, r.Detail.Message)
			}
			return
		}

		r := res.Body.CreateItemResponse.ResponseMessages.CreateItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
		} else {
			resBody = res.Body
		}
		return
	}
}
