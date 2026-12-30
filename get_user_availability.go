package ews

import (
	"fmt"
)

type GetUserAvailabilityReq struct {
	RequestEnvelope
	Header RequestHeader                  `xml:"soap:Header"`
	Body   GetUserAvailabilityRequestBody `xml:"soap:Body"`
}

type GetUserAvailabilityRequestBody struct {
	GetUserAvailabilityRequest GetUserAvailabilityRequest `xml:"m:GetUserAvailabilityRequest"`
}

type GetUserAvailabilityRequest struct {
	MailboxDataArray    MailboxDataArray    `xml:"m:MailboxDataArray"`
	FreeBusyViewOptions FreeBusyViewOptions `xml:"t:FreeBusyViewOptions"`
}

func (s Server) newGetUserAvailabilityReq(mails []string, timeWindow TimeWindow) GetUserAvailabilityReq {
	var mailBoxes []MailboxData
	for _, v := range mails {
		mailBoxes = append(mailBoxes, MailboxData{
			Email: Email{
				Address: v,
			},
			AttendeeType:     AttendeeTypeRequired,
			ExcludeConflicts: false,
		})
	}

	return GetUserAvailabilityReq{
		RequestEnvelope: *s.conf.DefaultEnvelope,
		Header:          *s.conf.DefaultHeader,
		Body: GetUserAvailabilityRequestBody{
			GetUserAvailabilityRequest: GetUserAvailabilityRequest{
				MailboxDataArray: MailboxDataArray{
					MailboxData: mailBoxes,
				},
				FreeBusyViewOptions: FreeBusyViewOptions{
					TimeWindow:                      timeWindow,
					MergedFreeBusyIntervalInMinutes: 30,
					RequestedView:                   "Detailed",
				},
			},
		},
	}
}

type GetUserAvailabilityRes struct {
	ResponseEnvelope
	Header ResponseHeader                  `xml:"Header"`
	Body   GetUserAvailabilityResponseBody `xml:"Body"`
}

type GetUserAvailabilityResponseBody struct {
	Fault                       *Fault                      `xml:"Fault,omitempty"`
	GetUserAvailabilityResponse GetUserAvailabilityResponse `xml:"GetUserAvailabilityResponse"`
}

type GetUserAvailabilityResponse struct {
	FreeBusyResponseArray FreeBusyResponseArray `xml:"FreeBusyResponseArray>FreeBusyResponse"`
}

func (s Server) GetUserAvailability(mails []string, startTime, endTime string, ignoreErrorsInArray ...bool) (out FreeBusyResponseArray, err error) {
	var res GetUserAvailabilityRes
	err = s.Call("GetUserAvailability", s.newGetUserAvailabilityReq(mails, TimeWindow{StartTime: startTime, EndTime: endTime}), &res)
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

		r := res.Body.GetUserAvailabilityResponse.FreeBusyResponseArray

		if len(ignoreErrorsInArray) > 0 {
			if !ignoreErrorsInArray[0] {
				for _, v := range r {
					if r := v.ResponseMessage; r.ResponseClass == "Error" {
						err = fmt.Errorf("%s %s", r.ResponseCode, r.MessageText)
					}
				}
			}
		}

		out = r

		return
	}
}
