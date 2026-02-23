package methods

import (
	"fmt"

	"github.com/daostas/ews/types"
)

type DeleteItemReq struct {
	types.RequestEnvelope

	Header types.RequestHeader `xml:"soap:Header"`
	Body   DeleteItemBody      `xml:"soap:Body"`
}

type DeleteItemBody struct {
	DeleteItem DeleteItemRequest `xml:"m:DeleteItem"`
}

type DeleteItemRequest struct {
	DeleteType               DeleteType    `xml:"DeleteType,attr"`
	SendMeetingCancellations string        `xml:"SendMeetingCancellations,attr"`
	ItemIds                  types.ItemIds `xml:"m:ItemIds"`
}

type DeleteType string

const (
	// HardDelete The item or folder will be permanently deleted.
	HardDelete DeleteType = "HardDelete"

	// SoftDelete The item or folder will be moved to the dumpster. Items and folders in the dumpster can be recovered.
	SoftDelete DeleteType = "SoftDelete"

	// MoveToDeletedItems The item or folder will be moved to the mailbox' Deleted Items folder.
	MoveToDeletedItems DeleteType = "MoveToDeletedItems"
)

type DeleteItemRes struct {
	types.ResponseEnvelope
	Header types.ResponseHeader `xml:"Header"`
	Body   DeleteItemResBody    `xml:"Body"`
}
type DeleteItemResBody struct {
	Fault              *types.Fault       `xml:"Fault,omitempty"`
	DeleteItemResponse DeleteItemResponse `xml:"DeleteItemResponse"`
}

type DeleteItemResponse struct {
	ResponseMessages DeleteItemResponseMessages `xml:"ResponseMessages"`
}

type DeleteItemResponseMessages struct {
	DeleteItemResponseMessage DeleteItemResponseMessage `xml:"DeleteItemResponseMessage"`
}

type DeleteItemResponseMessage struct {
	types.ResponseMessage
}

func (s Server) newDeleteItemReq(id, changeKey string, deleteMode DeleteType) DeleteItemReq {
	return DeleteItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: DeleteItemBody{
			DeleteItem: DeleteItemRequest{
				DeleteType:               deleteMode,
				SendMeetingCancellations: "SendToAllAndSaveCopy",
				ItemIds: types.ItemIds{
					ItemId: types.ItemId{
						Id:        id,
						ChangeKey: changeKey,
					},
				},
			},
		},
	}
}

func (s Server) DeleteItem(id, changeKey string, deleteMode DeleteType) (resBody DeleteItemResBody, err error) {
	res := DeleteItemRes{}
	err = s.Call("DeleteItem", s.newDeleteItemReq(id, changeKey, deleteMode), &res)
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

		r := res.Body.DeleteItemResponse.ResponseMessages.DeleteItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
		} else {
			resBody = res.Body
		}
		return
	}
}
