package ews

import (
	"encoding/xml"
	"fmt"
	"strings"
)

const defaultFindLimit = 50

// FindMessagesOptions - параметры выборки писем из папки «Входящие»
type FindMessagesOptions struct {
	// Limit - сколько писем вернуть за один запрос, по умолчанию 50
	Limit      int
	Offset     int
	UnreadOnly bool
}

// FindMessagesResult - страница писем, начиная с самых старых
type FindMessagesResult struct {
	Items []FoundItem
	// Total - сколько всего писем подходит под условия
	Total int
	// HasMore - за этой страницей есть ещё письма
	HasMore bool
}

// FoundItem - найденный элемент. Во «Входящих» бывают не только письма (Message),
// но и приглашения, ответы на встречи и т.п. - это видно по Type
type FoundItem struct {
	Type   string
	ItemId ItemId
}

// IncomingMessage - полученное письмо
type IncomingMessage struct {
	Type      string
	ItemId    ItemId
	ItemClass string
	Subject   string
	// Body - всё тело письма простым текстом, вместе с цитатой
	Body string
	// UniqueBody - только то, что написано в этом письме, без цитаты предыдущих
	UniqueBody string
	// From - от чьего имени письмо, Sender - кто его фактически отправил
	From              Mailbox
	Sender            Mailbox
	DateTimeReceived  string
	IsRead            bool
	InternetMessageId string
	InReplyTo         string
	References        string
	ConversationId    string
	// Headers - служебные заголовки письма
	Headers []InternetMessageHeader
}

type InternetMessageHeader struct {
	Name  string `xml:"HeaderName,attr"`
	Value string `xml:",chardata"`
}

// Header возвращает все значения заголовка, имя сравнивается без учёта регистра
func (m IncomingMessage) Header(name string) []string {
	var values []string
	for _, h := range m.Headers {
		if strings.EqualFold(h.Name, name) {
			values = append(values, h.Value)
		}
	}
	return values
}

// IsAutoReply - автоответ («нет на месте») или письмо от робота по заголовкам и классу письма
func (m IncomingMessage) IsAutoReply() bool {
	for _, v := range m.Header("Auto-Submitted") {
		if !strings.EqualFold(strings.TrimSpace(v), "no") {
			return true
		}
	}
	class := strings.ToUpper(m.ItemClass)
	return strings.HasPrefix(class, "IPM.NOTE.RULES.") || strings.HasPrefix(class, "REPORT.")
}

type findItemReq struct {
	RequestEnvelope

	Header RequestHeader   `xml:"soap:Header"`
	Body   findItemReqBody `xml:"soap:Body"`
}

type findItemReqBody struct {
	FindItem findItemRequest `xml:"m:FindItem"`
}

// Порядок полей задан схемой EWS
type findItemRequest struct {
	Traversal       string           `xml:"Traversal,attr"`
	ItemShape       ItemShape        `xml:"m:ItemShape"`
	PageView        pageView         `xml:"m:IndexedPageItemView"`
	Restriction     *restriction     `xml:"m:Restriction,omitempty"`
	SortOrder       sortOrder        `xml:"m:SortOrder"`
	ParentFolderIds parentFolderList `xml:"m:ParentFolderIds"`
}

type pageView struct {
	MaxEntriesReturned int    `xml:"MaxEntriesReturned,attr"`
	Offset             int    `xml:"Offset,attr"`
	BasePoint          string `xml:"BasePoint,attr"`
}

type restriction struct {
	IsEqualTo isEqualTo `xml:"t:IsEqualTo"`
}

type isEqualTo struct {
	FieldURI FieldURI      `xml:"t:FieldURI"`
	Constant constantValue `xml:"t:FieldURIOrConstant>t:Constant"`
}

type constantValue struct {
	Value string `xml:"Value,attr"`
}

type sortOrder struct {
	FieldOrder fieldOrder `xml:"t:FieldOrder"`
}

type fieldOrder struct {
	Order    string   `xml:"Order,attr"`
	FieldURI FieldURI `xml:"t:FieldURI"`
}

type parentFolderList struct {
	Folder distinguishedFolder `xml:"t:DistinguishedFolderId"`
}

type distinguishedFolder struct {
	Id string `xml:"Id,attr"`
}

type findItemRes struct {
	ResponseEnvelope
	Body struct {
		Fault    *Fault `xml:"Fault"`
		Response struct {
			ResponseMessage
			RootFolder struct {
				Total    int  `xml:"TotalItemsInView,attr"`
				LastItem bool `xml:"IncludesLastItemInRange,attr"`
				Items    struct {
					List []struct {
						XMLName xml.Name
						ItemId  ItemId `xml:"ItemId"`
					} `xml:",any"`
				} `xml:"Items"`
			} `xml:"RootFolder"`
		} `xml:"FindItemResponse>ResponseMessages>FindItemResponseMessage"`
	} `xml:"Body"`
}

// FindMessages возвращает письма из папки «Входящие» ящика, под которым выполняется вход
func (s Server) FindMessages(opts FindMessagesOptions) (FindMessagesResult, error) {
	if opts.Limit <= 0 {
		opts.Limit = defaultFindLimit
	}

	find := findItemRequest{
		Traversal:       "Shallow",
		ItemShape:       ItemShape{BaseShape: "IdOnly"},
		PageView:        pageView{MaxEntriesReturned: opts.Limit, Offset: opts.Offset, BasePoint: "Beginning"},
		SortOrder:       sortOrder{FieldOrder: fieldOrder{Order: "Ascending", FieldURI: FieldURI{FieldURI: "item:DateTimeReceived"}}},
		ParentFolderIds: parentFolderList{Folder: distinguishedFolder{Id: "inbox"}},
	}
	if opts.UnreadOnly {
		find.Restriction = &restriction{IsEqualTo: isEqualTo{
			FieldURI: FieldURI{FieldURI: "message:IsRead"},
			Constant: constantValue{Value: "false"},
		}}
	}

	var res findItemRes
	err := s.Call("FindItem", findItemReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body:            findItemReqBody{FindItem: find},
	}, &res)
	if err != nil {
		return FindMessagesResult{}, err
	}
	if err = responseError("FindItem", res.Body.Fault, res.Body.Response.ResponseMessage); err != nil {
		return FindMessagesResult{}, err
	}

	folder := res.Body.Response.RootFolder
	result := FindMessagesResult{Total: folder.Total, HasMore: !folder.LastItem}
	for _, item := range folder.Items.List {
		result.Items = append(result.Items, FoundItem{Type: item.XMLName.Local, ItemId: item.ItemId})
	}
	return result, nil
}

type getMessageReq struct {
	RequestEnvelope

	Header RequestHeader     `xml:"soap:Header"`
	Body   getMessageReqBody `xml:"soap:Body"`
}

type getMessageReqBody struct {
	GetItem getMessageRequest `xml:"m:GetItem"`
}

type getMessageRequest struct {
	ItemShape messageShape `xml:"m:ItemShape"`
	ItemIds   ItemIds      `xml:"m:ItemIds"`
}

// Порядок полей задан схемой EWS
type messageShape struct {
	BaseShape      string     `xml:"t:BaseShape"`
	BodyType       string     `xml:"t:BodyType"`
	UniqueBodyType string     `xml:"t:UniqueBodyType"`
	Properties     []FieldURI `xml:"t:AdditionalProperties>t:FieldURI"`
}

type getMessageRes struct {
	ResponseEnvelope
	Body struct {
		Fault    *Fault `xml:"Fault"`
		Response struct {
			ResponseMessage
			Items struct {
				List []messageXML `xml:",any"`
			} `xml:"Items"`
		} `xml:"GetItemResponse>ResponseMessages>GetItemResponseMessage"`
	} `xml:"Body"`
}

type messageXML struct {
	XMLName           xml.Name
	ItemId            ItemId                  `xml:"ItemId"`
	ItemClass         string                  `xml:"ItemClass"`
	Subject           string                  `xml:"Subject"`
	Body              BodyContent             `xml:"Body"`
	UniqueBody        BodyContent             `xml:"UniqueBody"`
	From              Mailbox                 `xml:"From>Mailbox"`
	Sender            Mailbox                 `xml:"Sender>Mailbox"`
	DateTimeReceived  string                  `xml:"DateTimeReceived"`
	IsRead            bool                    `xml:"IsRead"`
	InternetMessageId string                  `xml:"InternetMessageId"`
	InReplyTo         string                  `xml:"InReplyTo"`
	References        string                  `xml:"References"`
	ConversationId    SimpleId                `xml:"ConversationId"`
	Headers           []InternetMessageHeader `xml:"InternetMessageHeaders>InternetMessageHeader"`
}

// GetMessage загружает письмо целиком. Письмо при этом не помечается прочитанным
func (s Server) GetMessage(itemId string) (IncomingMessage, error) {
	var res getMessageRes
	err := s.Call("GetItem", getMessageReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: getMessageReqBody{GetItem: getMessageRequest{
			ItemShape: messageShape{
				BaseShape:      "AllProperties",
				BodyType:       "Text",
				UniqueBodyType: "Text",
				Properties: []FieldURI{
					{FieldURI: "item:UniqueBody"},
					{FieldURI: "item:InternetMessageHeaders"},
				},
			},
			ItemIds: ItemIds{ItemId: ItemId{Id: itemId}},
		}},
	}, &res)
	if err != nil {
		return IncomingMessage{}, err
	}
	if err = responseError("GetItem", res.Body.Fault, res.Body.Response.ResponseMessage); err != nil {
		return IncomingMessage{}, err
	}
	if len(res.Body.Response.Items.List) == 0 {
		return IncomingMessage{}, fmt.Errorf("ews GetItem: empty response")
	}

	m := res.Body.Response.Items.List[0]
	return IncomingMessage{
		Type:              m.XMLName.Local,
		ItemId:            m.ItemId,
		ItemClass:         m.ItemClass,
		Subject:           m.Subject,
		Body:              m.Body.Content,
		UniqueBody:        m.UniqueBody.Content,
		From:              m.From,
		Sender:            m.Sender,
		DateTimeReceived:  m.DateTimeReceived,
		IsRead:            m.IsRead,
		InternetMessageId: m.InternetMessageId,
		InReplyTo:         m.InReplyTo,
		References:        m.References,
		ConversationId:    m.ConversationId.Id,
		Headers:           m.Headers,
	}, nil
}

type markReadReq struct {
	RequestEnvelope

	Header RequestHeader   `xml:"soap:Header"`
	Body   markReadReqBody `xml:"soap:Body"`
}

type markReadReqBody struct {
	UpdateItem markReadRequest `xml:"m:UpdateItem"`
}

type markReadRequest struct {
	MessageDisposition  string         `xml:"MessageDisposition,attr"`
	ConflictResolution  string         `xml:"ConflictResolution,attr"`
	SuppressReadReceipt bool           `xml:"SuppressReadReceipts,attr"`
	ItemChange          markReadChange `xml:"m:ItemChanges>t:ItemChange"`
}

type markReadChange struct {
	ItemId ItemId        `xml:"t:ItemId"`
	Field  markReadField `xml:"t:Updates>t:SetItemField"`
}

type markReadField struct {
	FieldURI FieldURI `xml:"t:FieldURI"`
	IsRead   bool     `xml:"t:Message>t:IsRead"`
}

type markReadRes struct {
	ResponseEnvelope
	Body struct {
		Fault    *Fault          `xml:"Fault"`
		Response ResponseMessage `xml:"UpdateItemResponse>ResponseMessages>UpdateItemResponseMessage"`
	} `xml:"Body"`
}

// MarkAsRead помечает письмо прочитанным. itemId берётся из FindMessages или GetMessage
func (s Server) MarkAsRead(itemId ItemId) error {
	var res markReadRes
	err := s.Call("UpdateItem", markReadReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: markReadReqBody{UpdateItem: markReadRequest{
			MessageDisposition:  "SaveOnly",
			ConflictResolution:  string(AlwaysOverwrite),
			SuppressReadReceipt: true,
			ItemChange: markReadChange{
				ItemId: itemId,
				Field:  markReadField{FieldURI: FieldURI{FieldURI: "message:IsRead"}, IsRead: true},
			},
		}},
	}, &res)
	if err != nil {
		return err
	}
	return responseError("UpdateItem", res.Body.Fault, res.Body.Response)
}

func responseError(action string, fault *Fault, message ResponseMessage) error {
	if fault != nil {
		if fault.Detail.Message == "" {
			return fmt.Errorf("ews %s: %s %s", action, fault.FaultCode.Value, fault.FaultString)
		}
		return fmt.Errorf("ews %s: %s %s", action, fault.Detail.ResponseCode, fault.Detail.Message)
	}
	switch message.ResponseClass {
	case "Success", "Warning":
		return nil
	case "":
		return fmt.Errorf("ews %s: unexpected response", action)
	}
	return fmt.Errorf("ews %s: %s %s", action, message.ResponseCode, message.MessageText)
}
