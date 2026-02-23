package types

type TimeZoneContext struct {
	TimeZoneDefinition TimeZoneDefinition `xml:"t:TimeZoneDefinition"`
}

type TimeZoneDefinition struct {
	Name              string            `xml:"Name,attr"`
	Id                string            `xml:"Id,attr"`
	Periods           Periods           `xml:"t:Periods"`
	TransitionsGroups TransitionsGroups `xml:"t:TransitionsGroups"`
	Transitions       Transitions       `xml:"t:Transitions"`
}

type Periods struct {
	Period Period `xml:"t:Period"`
}

type Period struct {
	Bias string `xml:"Bias,attr"`
	Name string `xml:"Name,attr"`
	Id   string `xml:"Id,attr"`
}

type TransitionsGroups struct {
	TransitionsGroup TransitionsGroup `xml:"t:TransitionsGroup"`
}

type TransitionsGroup struct {
	Id         string     `xml:"Id,attr"`
	Transition Transition `xml:"t:Transition"`
}

type Transitions struct {
	Transition Transition `xml:"t:Transition"`
}

type Transition struct {
	To To `xml:"t:To"`
}

type To struct {
	Kind string `xml:"Kind,attr"`
	Id   string `xml:",chardata"`
}

type TimeZone struct {
	Bias         int      `xml:"Bias"`
	StandardTime TimeInfo `xml:"StandardTime"`
	DaylightTime TimeInfo `xml:"DaylightTime"`
}

type TimeInfo struct {
	Bias      int    `xml:"Bias"`
	Time      string `xml:"Time"`
	DayOrder  int    `xml:"DayOrder"`
	Month     int    `xml:"Month"`
	DayOfWeek string `xml:"DayOfWeek"`
}
