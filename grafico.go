
package main

import "fmt"

func GraficoSVG() string {
	r := Analyze(DemoInput())
	max := 1.0
	for _, it := range r.Items {
		if it.Value > max {
			max = it.Value
		}
	}
	bars := ""
	for i, it := range r.Items {
		h := it.Value / max * 260
		if h < 4 {
			h = 4
		}
		x := 70 + i*108
		fill := "#7c7cf4"
		if it.Bucket == "expiring" {
			fill = "#ffb02e"
		} else if it.Bucket == "expired" {
			fill = "#ff4d5e"
		}
		bars += fmt.Sprintf("<rect x=\"%d\" y=\"%.1f\" width=\"64\" height=\"%.1f\" rx=\"8\" fill=\"%s\"/><text x=\"%d\" y=\"392\" text-anchor=\"middle\" font-size=\"14\" fill=\"#aab6c6\">%.0fd</text>", x, 360-h, h, fill, x+32, it.Detail)
	}
	return fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 980 430\"><rect width=\"980\" height=\"430\" rx=\"24\" fill=\"#0b0e14\"/><text x=\"48\" y=\"56\" font-family=\"sans-serif\" font-size=\"30\" font-weight=\"700\" fill=\"#eef2f7\">ARA 1260 — contract value by expiry</text><line x1=\"48\" y1=\"360\" x2=\"932\" y2=\"360\" stroke=\"#ffffff33\"/>%s</svg>\n", bars)
}
