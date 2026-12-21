package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestReportOutputs(t *testing.T) {
	now := time.Date(2026, 12, 21, 18, 0, 0, 0, time.UTC)
	subj := SubjectInfo{
		URI:         "https://example.org/oslc/catalog",
		Name:        "Example OSLC Server",
		Description: "Evaluated by oslc-conform",
		Homepage:    "https://github.com/example/oslc-server",
		Revision:    "abc1234",
	}
	results := []TestResult{
		{
			ID:          "catalog-http-200",
			Category:    "catalog",
			Title:       "Catalog baseUrl returns HTTP 200 OK",
			SpecRef:     "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog",
			Level:       ReqMUST,
			Outcome:     OutcomePassed,
			Description: "HTTP 200 OK",
			TargetURI:   subj.URI,
			Timestamp:   now,
		},
		{
			ID:          "catalog-turtle-support",
			Category:    "catalog",
			Title:       "Catalog supports text/turtle content negotiation",
			SpecRef:     "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#rdfRepresentations",
			Level:       ReqSHOULD,
			Outcome:     OutcomeFailed,
			Description: "Returned application/xml",
			TargetURI:   subj.URI,
			Timestamp:   now,
		},
	}

	var earlBuf bytes.Buffer
	if err := WriteEARLReport(context.Background(), &earlBuf, subj, results); err != nil {
		t.Fatalf("WriteEARLReport failed: %v", err)
	}
	earlOut := earlBuf.String()
	for _, want := range []string{"#oslc-conform", "doap:revision", "abc1234", "earl:passed", "earl:failed"} {
		if !strings.Contains(earlOut, want) {
			t.Errorf("EARL output missing %q", want)
		}
	}

	summary := SolidSummary{
		Subject:     subj,
		ResultDate:  now.Format(time.RFC3339),
		ElapsedTime: 420,
		Features:    map[ReqLevel]OutcomeCounts{ReqMUST: {Passed: 1}, ReqSHOULD: {Failed: 1}},
		Categories:  map[string]OutcomeCounts{"catalog": {Passed: 1, Failed: 1}},
	}
	var htmlBuf bytes.Buffer
	if err := WriteHTMLReport(&htmlBuf, subj, summary, results); err != nil {
		t.Fatalf("WriteHTMLReport failed: %v", err)
	}
	htmlOut := htmlBuf.String()
	for _, want := range []string{"<!DOCTYPE html>", "Example OSLC Server", "MUST CONFORMANT", "catalog-http-200", "catalog-turtle-support", "report.ttl", "summary.json"} {
		if !strings.Contains(htmlOut, want) {
			t.Errorf("HTML output missing %q", want)
		}
	}
}
