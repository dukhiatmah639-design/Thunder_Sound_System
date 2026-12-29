package main

import (
	_ "embed"
	"encoding/xml"
	"strings"
)

//go:embed Thunder.xml
var thunder []byte

func eqBands(i int) string {
	var d struct {
		Curves []string `xml:"curve"`
	}
	if xml.Unmarshal(thunder, &d) != nil || len(d.Curves) != 3 || strings.Count(d.Curves[i], ";") != 19 {
		panic("Invalid built-in curve")
	}
	return "GraphicEQ: " + d.Curves[i] + "\r\n"
}
func xmlCurve(i int) string { return "Filter: ON HPQ Fc 95 Hz Q 0.7071\r\n" + eqBands(i) }
