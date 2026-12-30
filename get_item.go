package ews

import (
	"fmt"
)

type GetItemReq struct {
	RequestEnvelope

	Header RequestHeader      `xml:"soap:Header"`
	Body   GetItemRequestBody `xml:"soap:Body"`
}
type GetItemRequestBody struct {
	GetItem GetItemRequest `xml:"m:GetItem"`
}

type GetItemRequest struct {
	ItemShape ItemShape `xml:"m:ItemShape"`
	ItemIds   ItemIds   `xml:"m:ItemIds"`
}
type GetItemRes struct {
	ResponseEnvelope `xml:"Envelope"`
	Header           ResponseHeader      `xml:"Header"`
	Body             GetItemResponseBody `xml:"Body"`
}

type GetItemResponseBody struct {
	Fault           *Fault          `xml:"Fault,omitempty"`
	GetItemResponse GetItemResponse `xml:"GetItemResponse"`
}

type GetItemResponse struct {
	ResponseMessages GetItemResponseResponseMessages `xml:"ResponseMessages"`
}

type GetItemResponseResponseMessages struct {
	GetItemResponseMessage GetItemResponseMessage `xml:"GetItemResponseMessage"`
}

type GetItemResponseMessage struct {
	ResponseMessage
	Items Items `xml:"Items"`
}

func (s Server) newGetItemReq(itemId string) GetItemReq {
	return GetItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: GetItemRequestBody{
			GetItem: GetItemRequest{
				ItemShape: ItemShape{
					BaseShape: "AllProperties",
				},
				ItemIds: ItemIds{
					ItemId: ItemId{
						Id: itemId,
					},
				},
			},
		},
	}
}

func (s Server) GetItem(itemId string) (resBody GetItemResponseBody, err error) {
	res := GetItemRes{}
	err = s.Call("GetItem", s.newGetItemReq(itemId), &res)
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

		r := res.Body.GetItemResponse.ResponseMessages.GetItemResponseMessage.ResponseMessage
		if r.ResponseClass == "Error" {
			err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
		} else {
			resBody = res.Body
		}
		return
	}
}
