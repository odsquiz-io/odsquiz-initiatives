package models

import "time"

// MetricsFilter narrows the initiative metrics; From and To are midnights in America/Sao_Paulo, To
// inclusive.
type MetricsFilter struct {
	From     *time.Time `json:"from"`
	To       *time.Time `json:"to"`
	State    string     `json:"state"`
	City     string     `json:"city"`
	ODS      int        `json:"ods"`
	Type     string     `json:"type"`
	Interval string     `json:"interval"`
}

type MetricsOverview struct {
	Total        int64 `json:"total"`
	Active       int64 `json:"active"`
	Suspended    int64 `json:"suspended"`
	New          int64 `json:"new"`
	PeopleServed int64 `json:"people_served"`
}

type MetricsPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type MetricsGoal struct {
	ODSNumber    int   `json:"ods_number"`
	Initiatives  int64 `json:"initiatives"`
	PeopleServed int64 `json:"people_served"`
}

type MetricsPlace struct {
	State string `json:"state"`
	City  string `json:"city"`
	Count int64  `json:"count"`
}

type MetricsType struct {
	Type         string `json:"type"`
	Initiatives  int64  `json:"initiatives"`
	PeopleServed int64  `json:"people_served"`
}
