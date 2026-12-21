package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	rdflibgo "github.com/tggo/goRDFlib"
	"github.com/tggo/goRDFlib/rdfxml"
	"github.com/tggo/goRDFlib/turtle"
)

const (
	nsOSLC = "http://open-services.net/ns/core#"
	nsTRS  = "http://open-services.net/ns/core/trs#"
	nsLDP  = "http://www.w3.org/ns/ldp#"
)

type RunnerConfig struct {
	TargetCatalog string
	TRSURI        string
	Username      string
	Password      string
	JazzFormURL   string
	Cookie        string
	Timeout       time.Duration
	Filters       []string
	Statuses      []string
}

type TestDef struct {
	ID       string
	Category string
	Title    string
	SpecRef  string
	Level    ReqLevel
}

var AllTestDefs = []TestDef{
	// ServiceProviderCatalog rules (ported from ServiceProviderCatalogRdfXmlTests)
	{ID: "catalog-http-200", Category: "catalog", Title: "Catalog baseUrl returns HTTP 200 OK", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-content-type", Category: "catalog", Title: "Catalog response Content-Type is valid RDF/XML", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-valid-rdf", Category: "catalog", Title: "Catalog body parses as valid RDF graph", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-rdf-type", Category: "catalog", Title: "Catalog resource has rdf:type oslc:ServiceProviderCatalog", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-at-most-one-title", Category: "catalog", Title: "Catalog has at most one dcterms:title", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-has-title", Category: "catalog", Title: "Catalog has dcterms:title", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqSHOULD},
	{ID: "catalog-at-most-one-description", Category: "catalog", Title: "Catalog has at most one dcterms:description", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-at-most-one-publisher", Category: "catalog", Title: "Catalog has at most one dcterms:publisher", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-has-service-providers", Category: "catalog", Title: "Catalog references at least one oslc:serviceProvider or nested catalog", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProviderCatalog", Level: ReqMUST},
	{ID: "catalog-turtle-support", Category: "catalog", Title: "Catalog supports text/turtle content negotiation", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#rdfRepresentations", Level: ReqSHOULD},

	// ServiceProvider rules (ported from ServiceProviderRdfXmlTests)
	{ID: "sp-http-200", Category: "service-provider", Title: "ServiceProvider URI returns HTTP 200 OK", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqMUST},
	{ID: "sp-valid-rdf", Category: "service-provider", Title: "ServiceProvider body parses as valid RDF", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqMUST},
	{ID: "sp-rdf-type", Category: "service-provider", Title: "ServiceProvider has rdf:type oslc:ServiceProvider", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqMUST},
	{ID: "sp-at-most-one-title", Category: "service-provider", Title: "ServiceProvider has at most one dcterms:title", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqMUST},
	{ID: "sp-has-service", Category: "service-provider", Title: "ServiceProvider declares at least one oslc:service", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqMUST},
	{ID: "sp-each-service-has-one-domain", Category: "service-provider", Title: "Each oslc:Service has exactly one oslc:domain", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#service", Level: ReqMUST},
	{ID: "sp-creation-factories-valid", Category: "service-provider", Title: "Each oslc:CreationFactory has dcterms:title and oslc:creation", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#creationFactory", Level: ReqMUST},
	{ID: "sp-query-capabilities-valid", Category: "service-provider", Title: "Each oslc:QueryCapability has dcterms:title and oslc:queryBase", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#queryCapability", Level: ReqMUST},
	{ID: "sp-misplaced-params-ignored", Category: "service-provider", Title: "Misplaced query parameter (?oslc_cm:query) does not alter ServiceProvider response", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#serviceProvider", Level: ReqSHOULD},

	// ResourceShape rules (ported from CreationAndUpdate/ResourceShape tests)
	{ID: "shape-discoverable", Category: "shape", Title: "Referenced oslc:resourceShape URIs dereference as valid oslc:ResourceShape", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-shape.html", Level: ReqSHOULD},
	{ID: "shape-properties-valid", Category: "shape", Title: "ResourceShape oslc:Property definitions have name, propertyDefinition, and occurs", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-shape.html", Level: ReqMUST},

	// TRS 2.0 rules (ported from org.eclipse.lyo.testsuite.trs)
	{ID: "trs-http-200", Category: "trs", Title: "TRS endpoint returns HTTP 200 OK", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/trs/v3.0/os/tracked-resource-set.html", Level: ReqMUST},
	{ID: "trs-rdf-type", Category: "trs", Title: "TRS resource has rdf:type trs:TrackedResourceSet", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/trs/v3.0/os/tracked-resource-set.html", Level: ReqMUST},
	{ID: "trs-has-base", Category: "trs", Title: "TRS resource references trs:base", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/trs/v3.0/os/tracked-resource-set.html", Level: ReqMUST},
	{ID: "trs-has-changelog", Category: "trs", Title: "TRS resource contains trs:changeLog", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/trs/v3.0/os/tracked-resource-set.html", Level: ReqMUST},
	{ID: "trs-base-valid", Category: "trs", Title: "TRS Base resource dereferences and declares trs:cutoffEvent", SpecRef: "https://docs.oasis-open-projects.org/oslc-op/trs/v3.0/os/tracked-resource-set.html", Level: ReqMUST},
}

func (c RunnerConfig) shouldRun(d TestDef) bool {
	if len(c.Filters) > 0 {
		matched := false
		for _, f := range c.Filters {
			f = strings.ToLower(strings.TrimSpace(f))
			if f == "" {
				continue
			}
			if strings.Contains(strings.ToLower(d.ID), f) || strings.Contains(strings.ToLower(d.Category), f) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(c.Statuses) > 0 {
		matched := false
		for _, s := range c.Statuses {
			if strings.EqualFold(strings.TrimSpace(s), string(d.Level)) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

type httpFetcher struct {
	client      *http.Client
	username    string
	password    string
	jazzFormURL string
	cookie      string
	jazzAuthed  bool
}

func newHTTPFetcher(cfg RunnerConfig) *httpFetcher {
	jar, _ := cookiejar.New(nil)
	return &httpFetcher{
		client:      &http.Client{Timeout: cfg.Timeout, Jar: jar},
		username:    cfg.Username,
		password:    cfg.Password,
		jazzFormURL: cfg.JazzFormURL,
		cookie:      cfg.Cookie,
	}
}

func (f *httpFetcher) doJazzFormLogin(ctx context.Context) error {
	if f.jazzFormURL == "" || f.username == "" {
		return nil
	}
	form := url.Values{}
	form.Set("j_username", f.username)
	form.Set("j_password", f.password)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.jazzFormURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.ReadAll(resp.Body)
	f.jazzAuthed = true
	return nil
}

type fetchResp struct {
	StatusCode  int
	ContentType string
	Body        []byte
	FinalURL    string
}

func (f *httpFetcher) get(ctx context.Context, uri, accept string) (*fetchResp, error) {
	doOnce := func() (*fetchResp, string, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("Accept", accept)
		req.Header.Set("OSLC-Core-Version", "2.0")
		if f.cookie != "" {
			req.Header.Set("Cookie", f.cookie)
		} else if f.jazzFormURL == "" && f.username != "" {
			req.SetBasicAuth(f.username, f.password)
		}
		resp, err := f.client.Do(req)
		if err != nil {
			return nil, "", err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", err
		}
		return &fetchResp{
			StatusCode:  resp.StatusCode,
			ContentType: resp.Header.Get("Content-Type"),
			Body:        body,
			FinalURL:    resp.Request.URL.String(),
		}, resp.Header.Get("X-com-ibm-team-repository-web-auth-msg"), nil
	}

	res, authMsg, err := doOnce()
	if err != nil {
		return nil, err
	}
	if f.jazzFormURL != "" && (authMsg == "authrequired" || strings.Contains(res.FinalURL, "/authenticated/identity") || strings.Contains(res.FinalURL, "/oauth-authorize")) {
		if err := f.doJazzFormLogin(ctx); err != nil {
			return nil, err
		}
		res, _, err = doOnce()
		return res, err
	}
	return res, nil
}

func parseRDF(ctx context.Context, body []byte, contentType, baseURI string) (*rdflibgo.Graph, error) {
	g := rdflibgo.NewGraph(rdflibgo.WithBase(baseURI))
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	switch {
	case strings.Contains(ct, "turtle"):
		if err := turtle.Parse(ctx, g, bytes.NewReader(body), turtle.WithBase(baseURI)); err != nil {
			return nil, err
		}
		return g, nil
	default:
		if err := rdfxml.Parse(ctx, g, bytes.NewReader(body), rdfxml.WithBase(baseURI)); err != nil {
			// Fallback to turtle if server returned turtle with generic content-type
			g2 := rdflibgo.NewGraph(rdflibgo.WithBase(baseURI))
			if err2 := turtle.Parse(ctx, g2, bytes.NewReader(body), turtle.WithBase(baseURI)); err2 == nil {
				return g2, nil
			}
			return nil, err
		}
		return g, nil
	}
}

func collectObjects(ctx context.Context, g *rdflibgo.Graph, subj rdflibgo.Subject, pred rdflibgo.URIRef) []rdflibgo.Term {
	var out []rdflibgo.Term
	for obj, err := range g.Objects(ctx, subj, &pred) {
		if err != nil {
			break
		}
		out = append(out, obj)
	}
	return out
}

func collectSubjects(ctx context.Context, g *rdflibgo.Graph, pred rdflibgo.URIRef, obj rdflibgo.Term) []rdflibgo.Subject {
	var out []rdflibgo.Subject
	for s, err := range g.Subjects(ctx, &pred, obj) {
		if err != nil {
			break
		}
		if subj, ok := s.(rdflibgo.Subject); ok {
			out = append(out, subj)
		}
	}
	return out
}

func makeResult(d TestDef, outcome Outcome, desc, target string, dur time.Duration) TestResult {
	return TestResult{
		ID:          d.ID,
		Category:    d.Category,
		Title:       d.Title,
		SpecRef:     d.SpecRef,
		Level:       d.Level,
		Outcome:     outcome,
		Description: desc,
		TargetURI:   target,
		Timestamp:   time.Now().UTC(),
		Duration:    dur,
	}
}

func findDef(id string) TestDef {
	for _, d := range AllTestDefs {
		if d.ID == id {
			return d
		}
	}
	return TestDef{ID: id, Title: id, Level: ReqMUST}
}

func RunSuite(ctx context.Context, cfg RunnerConfig) []TestResult {
	fetcher := newHTTPFetcher(cfg)

	oslc := rdflibgo.NewNamespace(nsOSLC)
	dcterms := rdflibgo.NewNamespace(nsDCTERMS)
	trs := rdflibgo.NewNamespace(nsTRS)
	rdfType := rdflibgo.RDF.Type

	var results []TestResult
	record := func(id string, outcome Outcome, desc, target string, start time.Time) {
		d := findDef(id)
		if !cfg.shouldRun(d) {
			results = append(results, makeResult(d, OutcomeUntested, "Filtered out", target, 0))
			return
		}
		results = append(results, makeResult(d, outcome, desc, target, time.Since(start)))
	}

	// ---- 1. ServiceProviderCatalog Tests ----
	t0 := time.Now()
	catResp, catErr := fetcher.get(ctx, cfg.TargetCatalog, "application/rdf+xml")
	var catGraph *rdflibgo.Graph
	var catalogSubj rdflibgo.Subject
	var spURIs []string

	if catErr != nil {
		record("catalog-http-200", OutcomeFailed, fmt.Sprintf("HTTP GET failed: %v", catErr), cfg.TargetCatalog, t0)
		for _, id := range []string{"catalog-content-type", "catalog-valid-rdf", "catalog-rdf-type", "catalog-at-most-one-title", "catalog-has-title", "catalog-at-most-one-description", "catalog-at-most-one-publisher", "catalog-has-service-providers"} {
			record(id, OutcomeCantTell, "Skipped because catalog GET failed", cfg.TargetCatalog, t0)
		}
	} else {
		if catResp.StatusCode == http.StatusOK {
			record("catalog-http-200", OutcomePassed, "HTTP 200 OK", cfg.TargetCatalog, t0)
		} else {
			record("catalog-http-200", OutcomeFailed, fmt.Sprintf("Expected 200 OK, got %d", catResp.StatusCode), cfg.TargetCatalog, t0)
		}

		ct := strings.ToLower(strings.TrimSpace(strings.Split(catResp.ContentType, ";")[0]))
		if ct == "application/rdf+xml" || ct == "application/xml" || ct == "text/xml" {
			record("catalog-content-type", OutcomePassed, "Content-Type: "+catResp.ContentType, cfg.TargetCatalog, t0)
		} else {
			record("catalog-content-type", OutcomeFailed, "Unexpected Content-Type: "+catResp.ContentType, cfg.TargetCatalog, t0)
		}

		g, perr := parseRDF(ctx, catResp.Body, catResp.ContentType, cfg.TargetCatalog)
		if perr != nil {
			record("catalog-valid-rdf", OutcomeFailed, fmt.Sprintf("RDF parse error: %v", perr), cfg.TargetCatalog, t0)
		} else {
			catGraph = g
			n, _ := g.Len(ctx)
			record("catalog-valid-rdf", OutcomePassed, fmt.Sprintf("Parsed %d RDF triples", n), cfg.TargetCatalog, t0)
		}

		if catGraph != nil {
			catType := oslc.Term("ServiceProviderCatalog")
			subjs := collectSubjects(ctx, catGraph, rdfType, catType)
			if len(subjs) > 0 {
				catalogSubj = subjs[0]
				record("catalog-rdf-type", OutcomePassed, "Found oslc:ServiceProviderCatalog subject "+catalogSubj.String(), cfg.TargetCatalog, t0)
			} else {
				catalogSubj = rdflibgo.NewURIRefUnsafe(cfg.TargetCatalog)
				record("catalog-rdf-type", OutcomeFailed, "No resource with rdf:type oslc:ServiceProviderCatalog found", cfg.TargetCatalog, t0)
			}

			titles := collectObjects(ctx, catGraph, catalogSubj, dcterms.Term("title"))
			if len(titles) <= 1 {
				record("catalog-at-most-one-title", OutcomePassed, fmt.Sprintf("Found %d dcterms:title", len(titles)), cfg.TargetCatalog, t0)
			} else {
				record("catalog-at-most-one-title", OutcomeFailed, fmt.Sprintf("Expected <=1 dcterms:title, found %d", len(titles)), cfg.TargetCatalog, t0)
			}
			if len(titles) >= 1 {
				record("catalog-has-title", OutcomePassed, fmt.Sprintf("dcterms:title = %q", titles[0].String()), cfg.TargetCatalog, t0)
			} else {
				record("catalog-has-title", OutcomeFailed, "Missing dcterms:title", cfg.TargetCatalog, t0)
			}

			descs := collectObjects(ctx, catGraph, catalogSubj, dcterms.Term("description"))
			if len(descs) <= 1 {
				record("catalog-at-most-one-description", OutcomePassed, fmt.Sprintf("Found %d dcterms:description", len(descs)), cfg.TargetCatalog, t0)
			} else {
				record("catalog-at-most-one-description", OutcomeFailed, fmt.Sprintf("Expected <=1 dcterms:description, found %d", len(descs)), cfg.TargetCatalog, t0)
			}

			pubs := collectObjects(ctx, catGraph, catalogSubj, dcterms.Term("publisher"))
			if len(pubs) <= 1 {
				record("catalog-at-most-one-publisher", OutcomePassed, fmt.Sprintf("Found %d dcterms:publisher", len(pubs)), cfg.TargetCatalog, t0)
			} else {
				record("catalog-at-most-one-publisher", OutcomeFailed, fmt.Sprintf("Expected <=1 dcterms:publisher, found %d", len(pubs)), cfg.TargetCatalog, t0)
			}

			sps := collectObjects(ctx, catGraph, catalogSubj, oslc.Term("serviceProvider"))
			nestedCats := collectObjects(ctx, catGraph, catalogSubj, oslc.Term("serviceProviderCatalog"))
			for _, sp := range sps {
				if u, ok := sp.(rdflibgo.URIRef); ok {
					spURIs = append(spURIs, u.Value())
				}
			}
			if len(sps) > 0 || len(nestedCats) > 0 {
				record("catalog-has-service-providers", OutcomePassed, fmt.Sprintf("Found %d serviceProviders and %d nested catalogs", len(sps), len(nestedCats)), cfg.TargetCatalog, t0)
			} else {
				record("catalog-has-service-providers", OutcomeFailed, "Catalog contains neither oslc:serviceProvider nor oslc:serviceProviderCatalog", cfg.TargetCatalog, t0)
			}
		} else {
			for _, id := range []string{"catalog-rdf-type", "catalog-at-most-one-title", "catalog-has-title", "catalog-at-most-one-description", "catalog-at-most-one-publisher", "catalog-has-service-providers"} {
				record(id, OutcomeCantTell, "Skipped because catalog RDF parsing failed", cfg.TargetCatalog, t0)
			}
		}
	}

	// Catalog Turtle content negotiation
	tTtl := time.Now()
	ttlResp, ttlErr := fetcher.get(ctx, cfg.TargetCatalog, "text/turtle")
	if ttlErr != nil || ttlResp.StatusCode != http.StatusOK {
		record("catalog-turtle-support", OutcomeFailed, fmt.Sprintf("Turtle GET failed (err=%v)", ttlErr), cfg.TargetCatalog, tTtl)
	} else {
		gTtl := rdflibgo.NewGraph(rdflibgo.WithBase(cfg.TargetCatalog))
		if err := turtle.Parse(ctx, gTtl, bytes.NewReader(ttlResp.Body), turtle.WithBase(cfg.TargetCatalog)); err != nil {
			record("catalog-turtle-support", OutcomeFailed, fmt.Sprintf("Invalid Turtle response (%s): %v", ttlResp.ContentType, err), cfg.TargetCatalog, tTtl)
		} else {
			n, _ := gTtl.Len(ctx)
			record("catalog-turtle-support", OutcomePassed, fmt.Sprintf("Valid text/turtle (%d triples)", n), cfg.TargetCatalog, tTtl)
		}
	}

	// ---- 2. ServiceProvider Tests ----
	var shapeURIs []string
	if len(spURIs) == 0 {
		for _, id := range []string{"sp-http-200", "sp-valid-rdf", "sp-rdf-type", "sp-at-most-one-title", "sp-has-service", "sp-each-service-has-one-domain", "sp-creation-factories-valid", "sp-query-capabilities-valid", "sp-misplaced-params-ignored"} {
			record(id, OutcomeCantTell, "No ServiceProvider URI discovered from catalog", cfg.TargetCatalog, time.Now())
		}
	} else {
		spURI := spURIs[0]
		tSP := time.Now()
		spResp, spErr := fetcher.get(ctx, spURI, "application/rdf+xml")
		if spErr != nil || spResp.StatusCode != http.StatusOK {
			record("sp-http-200", OutcomeFailed, fmt.Sprintf("GET %s failed: err=%v", spURI, spErr), spURI, tSP)
			for _, id := range []string{"sp-valid-rdf", "sp-rdf-type", "sp-at-most-one-title", "sp-has-service", "sp-each-service-has-one-domain", "sp-creation-factories-valid", "sp-query-capabilities-valid", "sp-misplaced-params-ignored"} {
				record(id, OutcomeCantTell, "ServiceProvider GET failed", spURI, tSP)
			}
		} else {
			record("sp-http-200", OutcomePassed, "HTTP 200 OK", spURI, tSP)
			spGraph, perr := parseRDF(ctx, spResp.Body, spResp.ContentType, spURI)
			if perr != nil {
				record("sp-valid-rdf", OutcomeFailed, fmt.Sprintf("RDF parse error: %v", perr), spURI, tSP)
			} else {
				n, _ := spGraph.Len(ctx)
				record("sp-valid-rdf", OutcomePassed, fmt.Sprintf("Parsed %d RDF triples", n), spURI, tSP)

				spSubjs := collectSubjects(ctx, spGraph, rdfType, oslc.Term("ServiceProvider"))
				var spSubj rdflibgo.Subject
				if len(spSubjs) > 0 {
					spSubj = spSubjs[0]
					record("sp-rdf-type", OutcomePassed, "Found oslc:ServiceProvider "+spSubj.String(), spURI, tSP)
				} else {
					spSubj = rdflibgo.NewURIRefUnsafe(spURI)
					record("sp-rdf-type", OutcomeFailed, "Missing rdf:type oslc:ServiceProvider", spURI, tSP)
				}

				spTitles := collectObjects(ctx, spGraph, spSubj, dcterms.Term("title"))
				if len(spTitles) <= 1 {
					record("sp-at-most-one-title", OutcomePassed, fmt.Sprintf("Found %d dcterms:title", len(spTitles)), spURI, tSP)
				} else {
					record("sp-at-most-one-title", OutcomeFailed, fmt.Sprintf("Expected <=1 dcterms:title, found %d", len(spTitles)), spURI, tSP)
				}

				services := collectObjects(ctx, spGraph, spSubj, oslc.Term("service"))
				if len(services) > 0 {
					record("sp-has-service", OutcomePassed, fmt.Sprintf("Found %d oslc:service entries", len(services)), spURI, tSP)
				} else {
					record("sp-has-service", OutcomeFailed, "No oslc:service declared", spURI, tSP)
				}

				// Each Service has exactly one oslc:domain + inspect CreationFactories & QueryCapabilities
				allDomainsOK := len(services) > 0
				cfTotal, cfValid := 0, 0
				qcTotal, qcValid := 0, 0
				for _, svc := range services {
					svcSubj, ok := svc.(rdflibgo.Subject)
					if !ok {
						allDomainsOK = false
						continue
					}
					domains := collectObjects(ctx, spGraph, svcSubj, oslc.Term("domain"))
					if len(domains) != 1 {
						allDomainsOK = false
					}
					for _, cf := range collectObjects(ctx, spGraph, svcSubj, oslc.Term("creationFactory")) {
						cfTotal++
						if cfSubj, ok := cf.(rdflibgo.Subject); ok {
							t := collectObjects(ctx, spGraph, cfSubj, dcterms.Term("title"))
							cr := collectObjects(ctx, spGraph, cfSubj, oslc.Term("creation"))
							if len(t) >= 1 && len(cr) == 1 {
								cfValid++
							}
							for _, sh := range collectObjects(ctx, spGraph, cfSubj, oslc.Term("resourceShape")) {
								if u, ok := sh.(rdflibgo.URIRef); ok {
									shapeURIs = append(shapeURIs, u.Value())
								}
							}
						}
					}
					for _, qc := range collectObjects(ctx, spGraph, svcSubj, oslc.Term("queryCapability")) {
						qcTotal++
						if qcSubj, ok := qc.(rdflibgo.Subject); ok {
							t := collectObjects(ctx, spGraph, qcSubj, dcterms.Term("title"))
							qb := collectObjects(ctx, spGraph, qcSubj, oslc.Term("queryBase"))
							if len(t) >= 1 && len(qb) == 1 {
								qcValid++
							}
							for _, sh := range collectObjects(ctx, spGraph, qcSubj, oslc.Term("resourceShape")) {
								if u, ok := sh.(rdflibgo.URIRef); ok {
									shapeURIs = append(shapeURIs, u.Value())
								}
							}
						}
					}
				}
				if allDomainsOK {
					record("sp-each-service-has-one-domain", OutcomePassed, fmt.Sprintf("All %d services have exactly 1 oslc:domain", len(services)), spURI, tSP)
				} else {
					record("sp-each-service-has-one-domain", OutcomeFailed, "One or more oslc:Service resources do not have exactly 1 oslc:domain", spURI, tSP)
				}

				if cfTotal == 0 {
					record("sp-creation-factories-valid", OutcomeInapplicable, "No CreationFactory declared", spURI, tSP)
				} else if cfValid == cfTotal {
					record("sp-creation-factories-valid", OutcomePassed, fmt.Sprintf("All %d CreationFactories have title and creation URI", cfTotal), spURI, tSP)
				} else {
					record("sp-creation-factories-valid", OutcomeFailed, fmt.Sprintf("%d/%d CreationFactories valid", cfValid, cfTotal), spURI, tSP)
				}

				if qcTotal == 0 {
					record("sp-query-capabilities-valid", OutcomeInapplicable, "No QueryCapability declared", spURI, tSP)
				} else if qcValid == qcTotal {
					record("sp-query-capabilities-valid", OutcomePassed, fmt.Sprintf("All %d QueryCapabilities have title and queryBase URI", qcTotal), spURI, tSP)
				} else {
					record("sp-query-capabilities-valid", OutcomeFailed, fmt.Sprintf("%d/%d QueryCapabilities valid", qcValid, qcTotal), spURI, tSP)
				}

				// Misplaced query param test
				tBad := time.Now()
				badURL := spURI + "?oslc_cm:query"
				badResp, badErr := fetcher.get(ctx, badURL, "application/rdf+xml")
				if badErr != nil || badResp.StatusCode != http.StatusOK {
					record("sp-misplaced-params-ignored", OutcomeFailed, fmt.Sprintf("GET %s failed: err=%v", badURL, badErr), badURL, tBad)
				} else {
					badGraph, bperr := parseRDF(ctx, badResp.Body, badResp.ContentType, badURL)
					if bperr != nil {
						record("sp-misplaced-params-ignored", OutcomeFailed, fmt.Sprintf("Parse error: %v", bperr), badURL, tBad)
					} else {
						n1, _ := spGraph.Len(ctx)
						n2, _ := badGraph.Len(ctx)
						if n1 == n2 {
							record("sp-misplaced-params-ignored", OutcomePassed, fmt.Sprintf("Response graph size unchanged (%d triples)", n1), badURL, tBad)
						} else {
							record("sp-misplaced-params-ignored", OutcomeFailed, fmt.Sprintf("Triple count changed: %d vs %d", n1, n2), badURL, tBad)
						}
					}
				}
			}
		}
	}

	// ---- 3. ResourceShape Tests ----
	if len(shapeURIs) == 0 {
		record("shape-discoverable", OutcomeInapplicable, "No oslc:resourceShape URI referenced", cfg.TargetCatalog, time.Now())
		record("shape-properties-valid", OutcomeInapplicable, "No oslc:resourceShape URI referenced", cfg.TargetCatalog, time.Now())
	} else {
		shURI := shapeURIs[0]
		tSh := time.Now()
		shResp, shErr := fetcher.get(ctx, shURI, "application/rdf+xml")
		if shErr != nil || shResp.StatusCode != http.StatusOK {
			record("shape-discoverable", OutcomeFailed, fmt.Sprintf("GET %s failed: err=%v", shURI, shErr), shURI, tSh)
			record("shape-properties-valid", OutcomeCantTell, "ResourceShape GET failed", shURI, tSh)
		} else {
			shGraph, perr := parseRDF(ctx, shResp.Body, shResp.ContentType, shURI)
			if perr != nil {
				record("shape-discoverable", OutcomeFailed, fmt.Sprintf("Parse error: %v", perr), shURI, tSh)
				record("shape-properties-valid", OutcomeCantTell, "ResourceShape parse failed", shURI, tSh)
			} else {
				shSubjs := collectSubjects(ctx, shGraph, rdfType, oslc.Term("ResourceShape"))
				if len(shSubjs) > 0 {
					record("shape-discoverable", OutcomePassed, fmt.Sprintf("Dereferenced ResourceShape %s", shURI), shURI, tSh)
					props := collectObjects(ctx, shGraph, shSubjs[0], oslc.Term("property"))
					propValid := 0
					for _, p := range props {
						if ps, ok := p.(rdflibgo.Subject); ok {
							name := collectObjects(ctx, shGraph, ps, oslc.Term("name"))
							pdef := collectObjects(ctx, shGraph, ps, oslc.Term("propertyDefinition"))
							occ := collectObjects(ctx, shGraph, ps, oslc.Term("occurs"))
							if len(name) == 1 && len(pdef) == 1 && len(occ) == 1 {
								propValid++
							}
						}
					}
					if len(props) == 0 {
						record("shape-properties-valid", OutcomeInapplicable, "ResourceShape has no oslc:property entries", shURI, tSh)
					} else if propValid == len(props) {
						record("shape-properties-valid", OutcomePassed, fmt.Sprintf("All %d oslc:Property entries have name, propertyDefinition, and occurs", len(props)), shURI, tSh)
					} else {
						record("shape-properties-valid", OutcomeFailed, fmt.Sprintf("%d/%d oslc:Property entries valid", propValid, len(props)), shURI, tSh)
					}
				} else {
					record("shape-discoverable", OutcomeFailed, "No rdf:type oslc:ResourceShape in response", shURI, tSh)
					record("shape-properties-valid", OutcomeCantTell, "No ResourceShape subject found", shURI, tSh)
				}
			}
		}
	}

	// ---- 4. TRS 2.0 Tests ----
	if cfg.TRSURI == "" {
		for _, id := range []string{"trs-http-200", "trs-rdf-type", "trs-has-base", "trs-has-changelog", "trs-base-valid"} {
			record(id, OutcomeInapplicable, "No --trs URI provided", "", time.Now())
		}
	} else {
		tTRS := time.Now()
		trsResp, trsErr := fetcher.get(ctx, cfg.TRSURI, "text/turtle, application/rdf+xml;q=0.9")
		if trsErr != nil || trsResp.StatusCode != http.StatusOK {
			record("trs-http-200", OutcomeFailed, fmt.Sprintf("GET %s failed: err=%v", cfg.TRSURI, trsErr), cfg.TRSURI, tTRS)
			for _, id := range []string{"trs-rdf-type", "trs-has-base", "trs-has-changelog", "trs-base-valid"} {
				record(id, OutcomeCantTell, "TRS GET failed", cfg.TRSURI, tTRS)
			}
		} else {
			record("trs-http-200", OutcomePassed, "HTTP 200 OK", cfg.TRSURI, tTRS)
			trsGraph, perr := parseRDF(ctx, trsResp.Body, trsResp.ContentType, cfg.TRSURI)
			if perr != nil {
				for _, id := range []string{"trs-rdf-type", "trs-has-base", "trs-has-changelog", "trs-base-valid"} {
					record(id, OutcomeFailed, fmt.Sprintf("TRS RDF parse error: %v", perr), cfg.TRSURI, tTRS)
				}
			} else {
				trsSubjs := collectSubjects(ctx, trsGraph, rdfType, trs.Term("TrackedResourceSet"))
				var trsSubj rdflibgo.Subject
				if len(trsSubjs) > 0 {
					trsSubj = trsSubjs[0]
					record("trs-rdf-type", OutcomePassed, "Found trs:TrackedResourceSet", cfg.TRSURI, tTRS)
				} else {
					trsSubj = rdflibgo.NewURIRefUnsafe(cfg.TRSURI)
					record("trs-rdf-type", OutcomeFailed, "Missing rdf:type trs:TrackedResourceSet", cfg.TRSURI, tTRS)
				}

				bases := collectObjects(ctx, trsGraph, trsSubj, trs.Term("base"))
				var baseURI string
				if len(bases) > 0 {
					if u, ok := bases[0].(rdflibgo.URIRef); ok {
						baseURI = u.Value()
					}
					record("trs-has-base", OutcomePassed, "trs:base = "+bases[0].String(), cfg.TRSURI, tTRS)
				} else {
					record("trs-has-base", OutcomeFailed, "Missing trs:base", cfg.TRSURI, tTRS)
				}

				clogs := collectObjects(ctx, trsGraph, trsSubj, trs.Term("changeLog"))
				if len(clogs) > 0 {
					record("trs-has-changelog", OutcomePassed, fmt.Sprintf("Found %d trs:changeLog", len(clogs)), cfg.TRSURI, tTRS)
				} else {
					record("trs-has-changelog", OutcomeFailed, "Missing trs:changeLog", cfg.TRSURI, tTRS)
				}

				if baseURI == "" {
					record("trs-base-valid", OutcomeCantTell, "No trs:base URI to dereference", cfg.TRSURI, tTRS)
				} else {
					tBase := time.Now()
					baseResp, baseErr := fetcher.get(ctx, baseURI, "text/turtle, application/rdf+xml;q=0.9")
					if baseErr != nil || baseResp.StatusCode != http.StatusOK {
						record("trs-base-valid", OutcomeFailed, fmt.Sprintf("GET %s failed: err=%v", baseURI, baseErr), baseURI, tBase)
					} else {
						baseGraph, berr := parseRDF(ctx, baseResp.Body, baseResp.ContentType, baseURI)
						if berr != nil {
							record("trs-base-valid", OutcomeFailed, fmt.Sprintf("TRS Base RDF parse error: %v", berr), baseURI, tBase)
						} else {
							cutoffPred := trs.Term("cutoffEvent")
							hasCutoff := false
							for _, err := range baseGraph.Triples(ctx, nil, &cutoffPred, nil) {
								if err == nil {
									hasCutoff = true
									break
								}
							}
							if hasCutoff {
								record("trs-base-valid", OutcomePassed, "TRS Base parsed and contains trs:cutoffEvent", baseURI, tBase)
							} else {
								record("trs-base-valid", OutcomeFailed, "TRS Base missing trs:cutoffEvent", baseURI, tBase)
							}
						}
					}
				}
			}
		}
	}

	return results
}
