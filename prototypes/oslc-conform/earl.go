package main

import (
	"context"
	"fmt"
	"io"
	"time"

	rdflibgo "github.com/tggo/goRDFlib"
	"github.com/tggo/goRDFlib/turtle"
)

const (
	nsEARL    = "http://www.w3.org/ns/earl#"
	nsDOAP    = "http://usefulinc.com/ns/doap#"
	nsDCTERMS = "http://purl.org/dc/terms/"
	nsFOAF    = "http://xmlns.com/foaf/0.1/"
	nsTD      = "http://www.w3.org/2006/03/test-description#"
	nsSPEC    = "http://www.w3.org/ns/spec#"
	nsOSLCT   = "http://open-services.net/ns/testsuite#"
)

type Outcome string

const (
	OutcomePassed       Outcome = "passed"
	OutcomeFailed       Outcome = "failed"
	OutcomeCantTell     Outcome = "cantTell"
	OutcomeUntested     Outcome = "untested"
	OutcomeInapplicable Outcome = "inapplicable"
)

type ReqLevel string

const (
	ReqMUST      ReqLevel = "MUST"
	ReqMUSTNOT   ReqLevel = "MUSTNOT"
	ReqSHOULD    ReqLevel = "SHOULD"
	ReqSHOULDNOT ReqLevel = "SHOULDNOT"
	ReqMAY       ReqLevel = "MAY"
)

type TestResult struct {
	ID          string
	Category    string
	Title       string
	SpecRef     string
	Level       ReqLevel
	Outcome     Outcome
	Description string
	TargetURI   string
	Timestamp   time.Time
	Duration    time.Duration
}

var Version = "dev"

type SubjectInfo struct {
	URI         string
	Name        string
	Description string
	Homepage    string
	Revision    string
}

func WriteEARLReport(ctx context.Context, w io.Writer, subject SubjectInfo, results []TestResult) error {
	g := rdflibgo.NewGraph()

	earl := rdflibgo.NewNamespace(nsEARL)
	doap := rdflibgo.NewNamespace(nsDOAP)
	dcterms := rdflibgo.NewNamespace(nsDCTERMS)
	foaf := rdflibgo.NewNamespace(nsFOAF)
	td := rdflibgo.NewNamespace(nsTD)
	spec := rdflibgo.NewNamespace(nsSPEC)
	oslct := rdflibgo.NewNamespace(nsOSLCT)

	_ = g.Bind(ctx, "earl", rdflibgo.NewURIRefUnsafe(nsEARL))
	_ = g.Bind(ctx, "doap", rdflibgo.NewURIRefUnsafe(nsDOAP))
	_ = g.Bind(ctx, "dcterms", rdflibgo.NewURIRefUnsafe(nsDCTERMS))
	_ = g.Bind(ctx, "foaf", rdflibgo.NewURIRefUnsafe(nsFOAF))
	_ = g.Bind(ctx, "td", rdflibgo.NewURIRefUnsafe(nsTD))
	_ = g.Bind(ctx, "spec", rdflibgo.NewURIRefUnsafe(nsSPEC))
	_ = g.Bind(ctx, "oslct", rdflibgo.NewURIRefUnsafe(nsOSLCT))

	rdfType := rdflibgo.RDF.Type

	// Assertor (this CLI harness)
	assertorURI := rdflibgo.NewURIRefUnsafe("https://github.com/eclipse-lyo/lyo.testsuite#oslc-conform")
	_ = g.Add(ctx, assertorURI, rdfType, earl.Term("Assertor"))
	_ = g.Add(ctx, assertorURI, rdfType, earl.Term("Software"))
	_ = g.Add(ctx, assertorURI, doap.Term("name"), rdflibgo.NewLiteral("OSLC Conformance Test Harness (oslc-conform)"))
	_ = g.Add(ctx, assertorURI, doap.Term("programming-language"), rdflibgo.NewLiteral("Go"))
	_ = g.Add(ctx, assertorURI, doap.Term("homepage"), rdflibgo.NewURIRefUnsafe("https://github.com/eclipse-lyo/lyo.testsuite"))
	_ = g.Add(ctx, assertorURI, foaf.Term("name"), rdflibgo.NewLiteral("Eclipse Lyo oslc-conform CLI"))
	if Version != "" {
		assertorVer := rdflibgo.NewBNode("assertor_version")
		_ = g.Add(ctx, assertorURI, doap.Term("release"), assertorVer)
		_ = g.Add(ctx, assertorVer, rdfType, doap.Term("Version"))
		_ = g.Add(ctx, assertorVer, doap.Term("revision"), rdflibgo.NewLiteral(Version))
	}

	// Test Subject
	subjURI := rdflibgo.NewURIRefUnsafe(subject.URI)
	_ = g.Add(ctx, subjURI, rdfType, earl.Term("TestSubject"))
	_ = g.Add(ctx, subjURI, rdfType, earl.Term("Software"))
	if subject.Name != "" {
		_ = g.Add(ctx, subjURI, doap.Term("name"), rdflibgo.NewLiteral(subject.Name))
	}
	if subject.Description != "" {
		_ = g.Add(ctx, subjURI, doap.Term("description"), rdflibgo.NewLiteral(subject.Description))
	}
	if subject.Homepage != "" {
		if hp, err := rdflibgo.NewURIRef(subject.Homepage); err == nil {
			_ = g.Add(ctx, subjURI, doap.Term("homepage"), hp)
		}
	}
	if subject.Revision != "" {
		subjVer := rdflibgo.NewBNode("subject_version")
		_ = g.Add(ctx, subjURI, doap.Term("release"), subjVer)
		_ = g.Add(ctx, subjVer, rdfType, doap.Term("Version"))
		_ = g.Add(ctx, subjVer, doap.Term("revision"), rdflibgo.NewLiteral(subject.Revision))
	}

	// Assertions
	for i, r := range results {
		testCaseURI := oslct.Term(r.ID)
		_ = g.Add(ctx, testCaseURI, rdfType, earl.Term("TestCase"))
		_ = g.Add(ctx, testCaseURI, rdfType, td.Term("TestCase"))
		_ = g.Add(ctx, testCaseURI, dcterms.Term("title"), rdflibgo.NewLiteral(r.Title))
		_ = g.Add(ctx, testCaseURI, spec.Term("requirementLevel"), spec.Term(string(r.Level)))
		if r.SpecRef != "" {
			if sr, err := rdflibgo.NewURIRef(r.SpecRef); err == nil {
				_ = g.Add(ctx, testCaseURI, td.Term("specificationReference"), sr)
			}
		}

		assertionNode := rdflibgo.NewBNode(fmt.Sprintf("assertion_%d", i+1))
		resultNode := rdflibgo.NewBNode(fmt.Sprintf("result_%d", i+1))

		_ = g.Add(ctx, assertionNode, rdfType, earl.Term("Assertion"))
		_ = g.Add(ctx, assertionNode, earl.Term("assertedBy"), assertorURI)
		_ = g.Add(ctx, assertionNode, earl.Term("subject"), subjURI)
		_ = g.Add(ctx, assertionNode, earl.Term("test"), testCaseURI)
		_ = g.Add(ctx, assertionNode, earl.Term("mode"), earl.Term("automatic"))
		_ = g.Add(ctx, assertionNode, earl.Term("result"), resultNode)

		_ = g.Add(ctx, resultNode, rdfType, earl.Term("TestResult"))
		_ = g.Add(ctx, resultNode, earl.Term("outcome"), earl.Term(string(r.Outcome)))
		_ = g.Add(ctx, resultNode, dcterms.Term("date"),
			rdflibgo.NewLiteral(r.Timestamp.UTC().Format(time.RFC3339), rdflibgo.WithDatatype(rdflibgo.XSDDateTime)))
		if r.Description != "" {
			_ = g.Add(ctx, resultNode, dcterms.Term("description"), rdflibgo.NewLiteral(r.Description))
		}
		if r.TargetURI != "" {
			_ = g.Add(ctx, resultNode, earl.Term("info"), rdflibgo.NewLiteral("Tested URI: "+r.TargetURI))
		}
	}

	return turtle.Serialize(ctx, g, w, turtle.WithPretty())
}
