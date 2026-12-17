
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Contract struct {
	ID     string  `json:"id"`
	Client string  `json:"client"`
	Value  float64 `json:"value"`
	Start  string  `json:"start"`
	End    string  `json:"end"`
	Status string  `json:"status"`
	Owner  string  `json:"owner"`
}
type Input struct {
	Reference string     `json:"reference"`
	Contracts []Contract `json:"contracts"`
}
type Item struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Detail float64 `json:"detail"`
	Bucket string  `json:"bucket"`
}
type Summary struct {
	TotalValue  float64 `json:"total_value"`
	ActiveValue float64 `json:"active_value"`
	Contracts   int     `json:"contracts"`
	Expiring60  int     `json:"expiring_60"`
	Expired     int     `json:"expired"`
	Average     float64 `json:"average"`
}
type Result struct {
	Headline float64 `json:"headline"`
	Summary  Summary `json:"summary"`
	Items    []Item  `json:"items"`
	ByStatus map[string]int `json:"by_status"`
	Largest  string  `json:"largest"`
}

func daysTo(ref, end string) int {
	r, e1 := time.Parse("2006-01-02", ref)
	e, e2 := time.Parse("2006-01-02", end)
	if e1 != nil || e2 != nil {
		return 0
	}
	return int(e.Sub(r).Hours() / 24)
}

func Analyze(in Input) Result {
	if in.Reference == "" {
		in.Reference = "2026-12-17"
	}
	res := Result{ByStatus: map[string]int{}, Items: []Item{}}
	largest := 0.0
	for _, c := range in.Contracts {
		d := daysTo(in.Reference, c.End)
		bucket := "other"
		switch {
		case d < 0 || c.Status == "expired":
			bucket = "expired"
			res.Summary.Expired++
		case d <= 60:
			bucket = "expiring"
			res.Summary.Expiring60++
		case c.Status == "active":
			bucket = "active"
		}
		if c.Status == "active" {
			res.Summary.ActiveValue += c.Value
		}
		res.Summary.TotalValue += c.Value
		res.ByStatus[c.Status]++
		if c.Value > largest {
			largest, res.Largest = c.Value, c.Client
		}
		res.Items = append(res.Items, Item{Name: c.ID + " · " + c.Client + " (" + c.Owner + ")", Value: c.Value, Detail: float64(d), Bucket: bucket})
	}
	res.Summary.Contracts = len(in.Contracts)
	if len(in.Contracts) > 0 {
		res.Summary.Average = res.Summary.TotalValue / float64(len(in.Contracts))
	}
	sort.Slice(res.Items, func(i, j int) bool { return res.Items[i].Detail < res.Items[j].Detail })
	res.Headline = res.Summary.ActiveValue
	return res
}

func DemoInput() Input {
	var in Input
	_ = json.Unmarshal([]byte(demoJSON), &in)
	return in
}

func DemoText() string {
	r := Analyze(DemoInput())
	s := "ARA 1260 — Commercial Contract Manager (demo, 2026-12-17)\n"
	for _, it := range r.Items {
		s += fmt.Sprintf("- %-42s %10.2f  %s  %.0f days\n", it.Name, it.Value, it.Bucket, it.Detail)
	}
	s += fmt.Sprintf("total %.2f · active %.2f · expiring<=60d %d · expired %d · average %.2f · largest %s\n",
		r.Summary.TotalValue, r.Summary.ActiveValue, r.Summary.Expiring60, r.Summary.Expired, r.Summary.Average, r.Largest)
	return s
}
