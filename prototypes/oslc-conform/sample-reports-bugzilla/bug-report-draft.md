# OSLC Conformance Audit: `adaptor-bugzilla-eclipse-archive`

## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 0.62 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 10 | 0 | 0 | 0 |
| `service-provider` | 8 | 0 | 0 | 1 |
| `shape` | 0 | 1 | 1 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **18** | **1** | **1** | **6** |

### Legacy Java Suite (`lyo.testsuite` CM v2) — 19.3 s (incl. Maven)
- **Runner:** `org.eclipse.lyo.testsuite.DynamicSuiteBuilder` (`testVersions=http://open-services.net/ns/cm#`, `supportQuery=true`)
- **Result:** **29 run, 19 passed, 1 failed, 7 errors, 2 skipped**.

---

## Prioritized Findings

> **Severity Rule:** Incorrectly implemented `SHOULD`/`MAY` features are prioritized at the same level as failed `MUST` requirements (**P1**).

### P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features

1. **Malformed RDF/XML (`rdf:parseType="Literal"`) in `ResourceShape` (`/services/resourceShapes/bugzillaChangeRequest`)** — Clauses: [`CORE-8`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-services-should-provide-and-accept-rdf-xml-representations-for-each-oslc-resource-to-preserve-compatibility-with-oslccore2-.x) (`SHOULD`), [`CORE-62`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-part-6-of-this-document-defines-the-mandatory-requirements-for-the-oslc-resource-shape-constraints-capability.-oslc-servers-should-support-resource-shapes-in-order-to-describe-oslc-server-managed-resources-and-validate-creation-and-update-requests.-oslc-servers-that-implement-resources-shapes-must-implement-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-part-6-of-this-multi-part-specification.x) (`MUST`), [`Resource Shape — dcterms:title`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-shape.html#cc-dcterms-title-is-used-to-provide-a-summary-of-oslc-resourceshape-and-oslc-property-resources.-its-value-should-be-a-literal-of-type-rdf-xmlliteral-that-is-valid-content-for-an-xhtml-span-element.-if-the-value-contains-no-xml-markup-then-it-may-be-represented-as-a-plain-text-literal-or-xsd-string.x)
   - **Observed:** `shape-discoverable` failed with `XML syntax error on line 355: element <span> closed by </description>` (`shape-properties-valid`: CANTTELL).
   - **Expected:** `rdf:XMLLiteral` / `rdf:parseType="Literal"` content inside ResourceShape descriptions MUST be well-formed XML.
   - **Repro:**
     ```bash
     curl -s -H "Accept: application/rdf+xml" "http://localhost:8180/services/resourceShapes/bugzillaChangeRequest"
     ```

2. **Malformed RDF/XML in QueryCapability responses (unescaped XML / `<?xml ...?>` inside bug descriptions)** — Clause: [`CORE-8`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-services-should-provide-and-accept-rdf-xml-representations-for-each-oslc-resource-to-preserve-compatibility-with-oslccore2-.x) (`SHOULD`, implemented incorrectly)
   - **Observed:** All 7 query/collection tests in `lyo.testsuite` crashed in Apache Jena RIOT with:
     - `The content of elements must consist of well-formed character data or markup.`
     - `The processing instruction target matching "[xX][mM][lL]" is not allowed.`
     Bugzilla bug descriptions containing raw XML snippets or `<?xml` declarations are serialized as `rdf:XMLLiteral` without XML escaping/sanitization.
   - **Expected:** Sanitize/escape non-XML text or emit plain `xsd:string` literals instead of invalid `rdf:XMLLiteral`.
   - **Repro:**
     ```bash
     curl -s -H "Accept: application/rdf+xml" \
       "http://localhost:8180/services/serviceProviders/812797286/bugzillaChangeRequests/query"
     ```

3. **ServiceProvider `oslc:domain` uses `http://www.bugzilla.org/rdf#` instead of `http://open-services.net/ns/cm#`** — (`DynamicSuiteBuilder.eachServiceHasOneDomain[0]` FAILED)
   - **Observed:** OSLC CM v2 clients discovering services by `oslc:domain <http://open-services.net/ns/cm#>` find no matching service (`oslc:domain` is set to `<http://www.bugzilla.org/rdf#>`).

### P2 — Minor / Documentation Notes
1. Homepage (`/`) lists `http://localhost:8180/services/rootsevices` (missing `r` in `rootservices`).

### P3 — Missing MAY Features
1. No `oslc:CreationFactory` ([`DIS-13`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#creationFactoryResourceShape)) — expected for a read-only archive.
2. No TRS endpoint ([`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x)).

---

## EARL 1.0 Conformance Report

- Generated file: `prototypes/oslc-cth-go/sample-reports-bugzilla/report.ttl`

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `http://localhost:8180/services/catalog/singleton` |
| **Target Codebase / Commit** | `OSLC/adaptor-bugzilla-eclipse-archive` (`main` @ `6961ba9`, PUBLIC) |
| **Timestamp (UTC)** | `2026-12-20T19:48:20Z` |
| **Test Suite(s)** | `oslc-cth-go` (Go) + `lyo.testsuite` (Java / JUnit) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` |
| **Test Environment** | Windows 11 amd64, Go `1.27.5`, OpenJDK Temurin `25.0.5.1`, Maven `3.10.3` |
| **Authentication** | None |
