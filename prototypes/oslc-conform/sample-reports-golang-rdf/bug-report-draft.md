## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 1.00 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 9 | 1 | 0 | 0 |
| `service-provider` | 8 | 0 | 0 | 1 |
| `shape` | 0 | 1 | 1 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **17** | **2** | **1** | **6** |

### Legacy Java Suite (`lyo.testsuite` RM v2) — 18.0 s (incl. Maven)
- **Runner:** `org.eclipse.lyo.testsuite.DynamicSuiteBuilder` (`testVersions=http://open-services.net/ns/rm#`, `supportQuery=true`)
- **Result:** **29 run, 20 passed, 0 failed, 7 errors, 2 skipped** (all 7 errors caused by malformed RDF/XML QName on `/requirements` — see P1 #1 below).

---

## Prioritized Findings

> **Severity Rule:** Incorrectly implemented `SHOULD`/`MAY` features are prioritized at the same level as failed `MUST` requirements (**P1**).

### P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features

1. **Malformed RDF/XML (invalid XML QName) on QueryCapability `/requirements`** — Clause: [`CORE-8`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-services-should-provide-and-accept-rdf-xml-representations-for-each-oslc-resource-to-preserve-compatibility-with-oslccore2-.x) (`SHOULD`, implemented incorrectly — blocks all RDF/XML clients)
   - **Observed:** `GET /oslc/service_provider/{id}/requirements` with `Accept: application/rdf+xml` emits an unprefixed full IRI as an XML element name because `oslc_rm` (`http://open-services.net/ns/rm#`) is not bound as a namespace prefix on the graph (and `goRDFlib v0.1.11` falls back to writing the raw URI):
     ```xml
     <http://open-services.net/ns/rm#decomposes rdf:resource="http://localhost:8810/?a=SDOC-HIGH-REQS-MANAGEMENT"/>
     ```
     Apache Jena RIOT fails on all 7 query/collection tests with: `Element or attribute "http:" do not match QName production: QName::=(NCName:)?NCName.`
   - **Expected:** Bind `oslc_rm` (`http://open-services.net/ns/rm#`) on the RDF graph (and/or upgrade `goRDFlib`) so RDF/XML output is always well-formed XML (`<oslc_rm:decomposes .../>`).
   - **Repro:**
     ```bash
     curl -s -H "Accept: application/rdf+xml" \
       "http://localhost:8810/oslc/service_provider/e526fe19bd024f2ea7c84b9bccaf1243/requirements"
     ```

2. **QueryCapability missing `rdfs:member` container triples and silently ignores `oslc.where`** — Clauses: [`QUERY-13`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-if-the-query-capability-that-declared-the-base-uri-does-not-declare-a-oslc-resourceshape-then-the-container-must-include-an-rdfs-member-reference-to-each-of-the-result-members.x) (`MUST`), [`QUERY-64`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-if-the-error-is-due-to-use-of-oslc.where-oslc.searchterms-oslc.orderby-or-oslc.select-and-that-query-parameter-is-not-supported-the-response-status-should-be-501-not-implemented.-implementations-that-do-not-support-a-specific-query-parameter-need-not-parse-or-validate-its-value.x) (`SHOULD`)
   - **Observed:** `GET /oslc/service_provider/{id}/requirements?oslc.where=dcterms:identifier="SDOC-HIGH-REQS-DECOMP"` returns all requirements unfiltered, with no `rdfs:member` container triples and no `oslc:ResponseInfo` / `oslc:totalCount`.
   - **Expected:** Include `rdfs:member` references from the query base URI to each returned requirement (`QUERY-13`), and either evaluate `oslc.where` or return `501 Not Implemented` (`QUERY-64`).
   - **Repro:**
     ```bash
     curl -s -H "Accept: text/turtle" \
       'http://localhost:8810/oslc/service_provider/e526fe19bd024f2ea7c84b9bccaf1243/requirements?oslc.where=dcterms:identifier="SDOC-HIGH-REQS-DECOMP"'
     ```

3. **Missing `OSLC-Core-Version` HTTP response header on RDF responses** — Clause: [`CORE-44`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-when-returning-an-rdf-response-an-oslc-server-must-return-the-oslc-core-version-header-set-to-the-core-specification-with-which-the-representation-complies.x) (`MUST`)
   - **Observed:** `GET /oslc/catalog`, `GET /oslc/service_provider/{id}`, and `GET .../requirements` omit the `OSLC-Core-Version` response header.
   - **Expected:** Return `OSLC-Core-Version: 2.0` (or `3.0`) on every OSLC RDF response.
   - **Repro:**
     ```bash
     curl -s -I -H "Accept: application/rdf+xml" "http://localhost:8810/oslc/catalog"
     ```

4. **Broken `oslc:resourceShape` URI returns HTTP 404** — Clauses: [`QUERY-1`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-a-query-capability-should-specify-exactly-one-oslc-resourceshape-and-that-shape-should-describe-the-query-result-container.x) (`SHOULD`), [`QUERY-2`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-the-resource-shape-referenced-by-oslc-resourceshape-must-declare-at-least-one-oslc-property-with-oslc-ismemberproperty-true-xsd-boolean-and-that-property-should-specify-exactly-one-oslc-valueshape-referencing-a-resource-shape-that-describes-the-referenced-members-of-that-container.x) (`MUST`), [`CORE-62`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-part-6-of-this-document-defines-the-mandatory-requirements-for-the-oslc-resource-shape-constraints-capability.-oslc-servers-should-support-resource-shapes-in-order-to-describe-oslc-server-managed-resources-and-validate-creation-and-update-requests.-oslc-servers-that-implement-resources-shapes-must-implement-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-part-6-of-this-multi-part-specification.x) (`MUST`)
   - **Observed:** `oslc:QueryCapability` references `<http://open-services.net/ns/rm/shapes/3.0#RequirementShape>`, which 301-redirects to `https://open-services.net/ns/rm/shapes/3.0` and returns **HTTP 404 Not Found** (`shape-discoverable` FAILED, `shape-properties-valid` CANTTELL).
   - **Expected:** Reference a dereferenceable `oslc:ResourceShape` URI describing the query result container.
   - **Repro:**
     ```bash
     curl -i -L "http://open-services.net/ns/rm/shapes/3.0#RequirementShape"
     ```

5. **Content negotiation gaps (`Accept` / `406` / Compact preview)** — Clauses: [`CORE-10`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-should-support-the-accept-header-and-whenever-possible-respond-with-one-of-the-content-types-requested-by-the-client.-when-the-accept-header-requests-an-unsupported-rdf-serialization-the-oslc-server-should-return-an-rdf-serialization-format-that-it-does-support-indicating-what-it-is-in-the-content-type-header.-if-the-server-gets-an-accept-header-for-some-non-rdf-content-type-say-atom-that-it-does-not-support-then-it-should-return-406-unacceptable.x) (`SHOULD`), [`RP-7`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#support_accept_header) (`MAY`), [`RP-8`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#x-compact-format) (`MUST`), [`RP-12`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#honor_prefer) (`MUST`)
   - **Observed:** `GET /?a=SDOC-HIGH-REQS-DECOMP` with `Accept: application/x-oslc-compact+xml` or `Accept: invalid/content-type` returns `200 OK` `text/html; charset=utf-8` instead of Compact XML or `406 Not Acceptable`.
   - **Expected:** Return `406 Not Acceptable` for unsupported non-RDF `Accept` headers (`CORE-10`), and support `Prefer: return=representation; include="http://open-services.net/ns/core#PreferCompact"` (`RP-12`) and/or `Accept: application/x-oslc-compact+xml` (`RP-8`).

6. **Unknown `/oslc/*` routes return `Parameter 'a' (requirement UID) is required.` instead of `404 Not Found`**
   - **Observed:** `GET /oslc/trs` falls through to the root handler and returns `Parameter 'a' (requirement UID) is required.` rather than `404 Not Found`; responses also emit an empty `Access-Control-Allow-Origin:` header when no `Origin` request header is present.

---

### P2 — Missing SHOULD Features

1. **Missing `dcterms:title` (and `dcterms:description`) on `oslc:ServiceProviderCatalog`** — Clause: [`ServiceProviderCatalogShape`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/core-shapes.html#ServiceProviderCatalogShape) (`catalog-has-title` FAILED)
   - **Observed:** `/oslc/catalog` has `0` `dcterms:title` and `0` `dcterms:description` properties.
   - **Expected:** Include `dcterms:title` on the `oslc:ServiceProviderCatalog` resource.

---

### P3 — Missing MAY Features

1. **No `oslc:CreationFactory` declared** — Clause: [`DIS-13`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#creationFactoryResourceShape) (`MAY`; `sp-creation-factories-valid`: INAPPLICABLE) — expected for a read-only server.
2. **No Tracked Resource Set (TRS) endpoint** — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`; `trs-*`: INAPPLICABLE).

---

## EARL 1.0 Conformance Report

__EARL_PLACEHOLDER__

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `http://localhost:8810/oslc/catalog` (local run with bundled `hellow-requirements/output/json/index.json`) |
| **Target Codebase / Commit** | `berezovskyi/golang-rdf` @ `66ce12b` (private repo) |
| **Timestamp (UTC)** | `2026-12-20T19:36:04Z` (Go CLI) / `2026-12-20T19:36:39Z` (Java suite) |
| **Test Suite(s)** | `oslc-cth-go` (Go prototype) + `lyo.testsuite` (Java / JUnit) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` (with untracked `prototypes/oslc-cth-go`) |
| **Test Environment** | Windows 11 amd64, Go `1.27.5` (`github.com/tggo/goRDFlib` @ `e9b11e2`), OpenJDK Temurin `25.0.5.1`, Maven `3.10.3` |
| **Authentication** | None (local unauthenticated run; no credentials used) |
