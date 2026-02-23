package types

type RequestHeader struct {
	RequestServerVersion RequestServerVersion `xml:"t:RequestServerVersion"`
	TimeZoneContext      TimeZoneContext      `xml:"t:TimeZoneContext"`
}

var DefaultRequestHeader = RequestHeader{
	RequestServerVersion: RequestServerVersion{Version: "Exchange2013"},
	TimeZoneContext: TimeZoneContext{
		TimeZoneDefinition: TimeZoneDefinition{
			//Name: "(UTC+05:00) Ашхабад, Ташкент",
			//Id:   "West Asia Standard Time",
			//Periods: Periods{
			//	Period: Period{
			//		Bias: "-P0DT5H0M0.0S",
			//		Name: "Standard",
			//		Id:   "Std",
			//	},
			//},
			Name: "UTC",
			Id:   "UTC",
			Periods: Periods{
				Period: Period{
					Bias: "PT0H0M0S", // или "-P0DT0H0M0.0S" — без смещения от UTC
					Name: "Standard",
					Id:   "Std",
				},
			},
			TransitionsGroups: TransitionsGroups{
				TransitionsGroup{
					Id: "0",
					Transition: Transition{
						To: To{
							Kind: "Period",
							Id:   "Std",
						},
					},
				},
			},
			Transitions: Transitions{
				Transition: Transition{
					To: To{
						Kind: "Group",
						Id:   "0",
					},
				},
			},
		},
	},
}

type ResponseHeader struct {
	ServerVersionInfo ServerVersionInfo `xml:"ServerVersionInfo"`
}
type RequestServerVersion struct {
	Version string `xml:"Version,attr"`
}

type ServerVersionInfo struct {
	MajorVersion     int    `xml:"MajorVersion,attr"`
	MinorVersion     int    `xml:"MinorVersion,attr"`
	MajorBuildNumber int    `xml:"MajorBuildNumber,attr"`
	MinorBuildNumber int    `xml:"MinorBuildNumber,attr"`
	Version          string `xml:"Version,attr"`
}
