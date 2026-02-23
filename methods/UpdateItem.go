package methods

import (
	"fmt"

	"github.com/daostas/ews/types"
)

type UpdateItemReq struct {
	types.RequestEnvelope

	Header types.RequestHeader   `xml:"soap:Header"`
	Body   UpdateItemRequestBody `xml:"soap:Body"`
}

type UpdateItemRequestBody struct {
	UpdateItem UpdateItemRequestUpdateItem `xml:"m:UpdateItem"`
}

type UpdateItemRequestUpdateItem struct {
	MessageDisposition                    string                       `xml:"MessageDisposition,attr"`
	ConflictResolution                    ConflictResolution           `xml:"ConflictResolution,attr"`
	SendMeetingInvitationsOrCancellations string                       `xml:"SendMeetingInvitationsOrCancellations,attr"`
	ItemChanges                           UpdateItemRequestItemChanges `xml:"m:ItemChanges"`
}

type ConflictResolution string

const (
	// NeverOverwrite Local property changes are discarded.
	NeverOverwrite ConflictResolution = "NeverOverwrite"

	// AutoResolve Local property changes are applied to the server unless the server-side copy is more recent than the local copy.
	AutoResolve ConflictResolution = "AutoResolve"

	// AlwaysOverwrite Local property changes overwrite server-side changes.
	AlwaysOverwrite ConflictResolution = "AlwaysOverwrite"
)

type UpdateItemRequestItemChanges struct {
	ItemChange UpdateItemRequestItemChange `xml:"t:ItemChange"`
}

type UpdateItemRequestItemChange struct {
	ItemId  types.ItemId             `xml:"t:ItemId"`
	Updates UpdateItemRequestUpdates `xml:"t:Updates"`
}

type UpdateItemRequestUpdates struct {
	SetItemFields    []*SetItemField   `xml:"t:SetItemField,omitempty"`
	DeleteItemFields []DeleteItemField `xml:"t:DeleteItemField"`
}

type SetItemField struct {
	FieldURI     *FieldURI                      `xml:"t:FieldURI,omitempty"`
	CalendarItem *UpdateItemRequestCalendarItem `xml:"t:CalendarItem,omitempty"`
}

type DeleteItemField struct {
	FieldURI FieldURI `xml:"t:FieldURI"`
}

type FieldURI struct {
	FieldURI string `xml:"FieldURI,attr"`
}

type UpdateItemRequestCalendarItem struct {
	Subject           string               `xml:"t:Subject,omitempty"`
	Start             string               `xml:"t:Start,omitempty"`
	End               string               `xml:"t:End,omitempty"`
	Location          string               `xml:"t:Location,omitempty"`
	Body              *types.BodyContent   `xml:"t:Body,omitempty"`
	RequiredAttendees *UpdateItemAttendees `xml:"t:RequiredAttendees,omitempty"`
	OptionalAttendees *UpdateItemAttendees `xml:"t:OptionalAttendees,omitempty"`
}
type UpdateItemAttendees struct {
	Attendees []UpdateItemAttendee `xml:"t:Attendee,omitempty"`
}

type UpdateItemAttendee struct {
	Mailbox          UpdateItemMailbox `xml:"t:Mailbox,omitempty"`
	ResponseType     string            `xml:"t:ResponseType,omitempty"`
	LastResponseTime string            `xml:"t:LastResponseTime,omitempty"`
}

type UpdateItemMailbox struct {
	Name         string `xml:"t:Name,omitempty"`
	EmailAddress string `xml:"t:EmailAddress,omitempty"`
	RoutingType  string `xml:"t:RoutingType,omitempty"`
	MailboxType  string `xml:"t:MailboxType,omitempty"`
}
type UpdateItemRes struct {
	types.ResponseEnvelope
	Header types.ResponseHeader   `xml:"Header"`
	Body   UpdateItemResponseBody `xml:"Body"`
}

type UpdateItemResponseBody struct {
	Fault              *types.Fault       `xml:"Fault,omitempty"`
	UpdateItemResponse UpdateItemResponse `xml:"UpdateItemResponse"`
}

type UpdateItemResponse struct {
	ResponseMessages UpdateItemResponseMessages `xml:"ResponseMessages"`
}

type UpdateItemResponseMessages struct {
	UpdateItemResponseMessage UpdateItemResponseMessage `xml:"UpdateItemResponseMessage"`
}

type UpdateItemResponseMessage struct {
	types.ResponseMessage
	Items           types.Items     `xml:"Items"`
	ConflictResults ConflictResults `xml:"ConflictResults"`
}
type ConflictResults struct {
	Count int `xml:"Count"`
}

func (s Server) newUpdateItemReqForDelete(id, changeId string, conflictResolution ConflictResolution) UpdateItemReq {
	return UpdateItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: UpdateItemRequestBody{
			UpdateItem: UpdateItemRequestUpdateItem{
				MessageDisposition:                    "SaveOnly",
				ConflictResolution:                    conflictResolution,
				SendMeetingInvitationsOrCancellations: "SendToAllAndSaveCopy",
				ItemChanges: UpdateItemRequestItemChanges{
					ItemChange: UpdateItemRequestItemChange{
						ItemId: types.ItemId{
							Id:        id,
							ChangeKey: changeId,
						},
						Updates: UpdateItemRequestUpdates{
							SetItemFields: nil,
							DeleteItemFields: []DeleteItemField{
								{FieldURI: FieldURI{FieldURI: "calendar:RequiredAttendees"}},
								{FieldURI: FieldURI{FieldURI: "calendar:OptionalAttendees"}},
							},
						},
					},
				},
			},
		},
	}
}

func NewUpdateItemReqForUpdate(id, changeId string, conflictResolution ConflictResolution, subject, start, end, location, body string, requiredAttendeeAddresses, optionalAttendeeAddresses []string) UpdateItemReq {
	var required *UpdateItemAttendees
	var optional *UpdateItemAttendees

	for _, v := range requiredAttendeeAddresses {
		if required == nil {
			required = &UpdateItemAttendees{}
		}
		if required.Attendees == nil {
			required.Attendees = make([]UpdateItemAttendee, 0)
		}
		required.Attendees = append(required.Attendees, UpdateItemAttendee{
			Mailbox: UpdateItemMailbox{
				EmailAddress: v,
			},
		})
	}

	for _, v := range optionalAttendeeAddresses {
		if optional == nil {
			optional = &UpdateItemAttendees{}
		}
		if optional.Attendees == nil {
			optional.Attendees = make([]UpdateItemAttendee, 0)
		}
		optional.Attendees = append(optional.Attendees, UpdateItemAttendee{
			Mailbox: UpdateItemMailbox{
				EmailAddress: v,
			},
		})
	}

	req := UpdateItemReq{
		RequestEnvelope: types.DefaultRequestEnvelope,
		Header:          types.DefaultRequestHeader,
		Body: UpdateItemRequestBody{
			UpdateItem: UpdateItemRequestUpdateItem{
				MessageDisposition:                    "SaveOnly",
				ConflictResolution:                    conflictResolution,
				SendMeetingInvitationsOrCancellations: "SendToAllAndSaveCopy",
				ItemChanges: UpdateItemRequestItemChanges{
					ItemChange: UpdateItemRequestItemChange{
						ItemId: types.ItemId{
							Id:        id,
							ChangeKey: changeId,
						},
						Updates: UpdateItemRequestUpdates{
							SetItemFields: []*SetItemField{
								{FieldURI: &FieldURI{FieldURI: "item:Subject"},
									CalendarItem: &UpdateItemRequestCalendarItem{
										Subject: subject,
									}},
								{FieldURI: &FieldURI{FieldURI: "calendar:Start"},
									CalendarItem: &UpdateItemRequestCalendarItem{
										Start: start,
									}},
								{FieldURI: &FieldURI{FieldURI: "calendar:End"},
									CalendarItem: &UpdateItemRequestCalendarItem{
										End: end,
									}},
								{FieldURI: &FieldURI{FieldURI: "calendar:Location"},
									CalendarItem: &UpdateItemRequestCalendarItem{
										Location: location,
									}},
								{FieldURI: &FieldURI{FieldURI: "item:Body"},
									CalendarItem: &UpdateItemRequestCalendarItem{
										Body: &types.BodyContent{
											BodyType:    "HTML",
											IsTruncated: false,
											Content:     body,
										},
									}},
							},
							DeleteItemFields: nil,
						},
					},
				},
			},
		},
	}

	if required != nil {
		if len(required.Attendees) != 0 {
			req.Body.UpdateItem.ItemChanges.ItemChange.Updates.SetItemFields = append(req.Body.UpdateItem.ItemChanges.ItemChange.Updates.SetItemFields, &SetItemField{
				FieldURI: &FieldURI{FieldURI: "calendar:RequiredAttendees"},
				CalendarItem: &UpdateItemRequestCalendarItem{
					RequiredAttendees: required,
				},
			})
		}
	}

	if optional != nil {
		if len(optional.Attendees) != 0 {
			req.Body.UpdateItem.ItemChanges.ItemChange.Updates.SetItemFields = append(req.Body.UpdateItem.ItemChanges.ItemChange.Updates.SetItemFields, &SetItemField{
				FieldURI: &FieldURI{FieldURI: "calendar:OptionalAttendees"},
				CalendarItem: &UpdateItemRequestCalendarItem{
					OptionalAttendees: optional,
				},
			})
		}
	}

	return req
}

func (s Server) UpdateItem(id, changeId string, conflictResolution ConflictResolution, subject, start, end, location, body string, requiredAttendeeAddresses, optionalAttendeeAddresses []string) (resBody UpdateItemResponseBody, err error) {
	var res UpdateItemRes

	err = s.Call("UpdateItem", s.newUpdateItemReqForDelete(id, changeId, conflictResolution), &res)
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

		r := res.Body.UpdateItemResponse.ResponseMessages.UpdateItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
			return
		}
	}

	itemId := res.Body.UpdateItemResponse.ResponseMessages.UpdateItemResponseMessage.Items.CalendarItem.ItemId
	id, changeId = itemId.Id, itemId.ChangeKey

	err = s.Call("UpdateItem",
		NewUpdateItemReqForUpdate(id, changeId, conflictResolution, subject, start, end, location, body, requiredAttendeeAddresses, optionalAttendeeAddresses),
		&res)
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

		r := res.Body.UpdateItemResponse.ResponseMessages.UpdateItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
		} else {
			resBody = res.Body
		}
		return
	}
}
