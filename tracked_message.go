package ews

import "fmt"

type createDraftRes struct {
	ResponseEnvelope
	Body struct {
		Fault    *Fault `xml:"Fault"`
		Response struct {
			ResponseMessage
			ItemId ItemId `xml:"Items>Message>ItemId"`
		} `xml:"CreateItemResponse>ResponseMessages>CreateItemResponseMessage"`
	} `xml:"Body"`
}

type sendItemReq struct {
	RequestEnvelope

	Header RequestHeader   `xml:"soap:Header"`
	Body   sendItemReqBody `xml:"soap:Body"`
}

type sendItemReqBody struct {
	SendItem sendItemRequest `xml:"m:SendItem"`
}

type sendItemRequest struct {
	SaveItemToFolder bool    `xml:"SaveItemToFolder,attr"`
	ItemIds          ItemIds `xml:"m:ItemIds"`
}

type sendItemRes struct {
	ResponseEnvelope
	Body struct {
		Fault    *Fault          `xml:"Fault"`
		Response ResponseMessage `xml:"SendItemResponse>ResponseMessages>SendItemResponseMessage"`
	} `xml:"Body"`
}

// SendTrackedMessage отправляет письмо и возвращает его Message-ID: по нему ответ находит исходное письмо
// (заголовки In-Reply-To и References). Письмо сначала сохраняется черновиком, чтобы прочитать Message-ID
func (s Server) SendTrackedMessage(subject, body string, recipients []string, importance Importance) (string, error) {
	draft := s.newCreateMessageItemReq(subject, body, recipients, importance)
	draft.Body.CreateItem.MessageDisposition = "SaveOnly"

	var created createDraftRes
	if err := s.Call("CreateItem", draft, &created); err != nil {
		return "", err
	}
	if err := responseError("CreateItem", created.Body.Fault, created.Body.Response.ResponseMessage); err != nil {
		return "", err
	}

	message, err := s.GetMessage(created.Body.Response.ItemId.Id)
	if err != nil {
		return "", err
	}
	if message.InternetMessageId == "" {
		return "", fmt.Errorf("ews: draft has no InternetMessageId, message is not sent")
	}

	var sent sendItemRes
	err = s.Call("SendItem", sendItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: sendItemReqBody{SendItem: sendItemRequest{
			SaveItemToFolder: true,
			ItemIds:          ItemIds{ItemId: message.ItemId},
		}},
	}, &sent)
	if err != nil {
		return "", err
	}
	if err = responseError("SendItem", sent.Body.Fault, sent.Body.Response); err != nil {
		return "", err
	}
	return message.InternetMessageId, nil
}
