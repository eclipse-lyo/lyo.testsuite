# OSLC Conformance Audit: `oslc-strictdoc-worker` (ECSS EARM)

## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 1.20 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 9 | 1 | 0 | 0 |
| `service-provider` | 8 | 0 | 0 | 1 |
| `shape` | 0 | 1 | 1 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **17** | **2** | **1** | **6** |

### Legacy Java Suite (`lyo.testsuite` RM v2) — 2.41 s
- **Runner:** `org.eclipse.lyo.testsuite.DynamicSuiteBuilder` (`testVersions=http://open-services.net/ns/rm#`, `supportQuery=true`)
- **Result:** **48 run, 26 passed, 4 failed, 0 errors, 18 skipped** (simple `oslc.where` equality and `<` comparison queries passed).

---

## Prioritized Findings

> **Severity Rule:** Incorrectly implemented `SHOULD`/`MAY` features are prioritized at the same level as failed `MUST` requirements (**P1**).

### P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features

1. **Missing `OSLC-Core-Version` HTTP response header on RDF responses** — Clause: [`CORE-44`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-when-returning-an-rdf-response-an-oslc-server-must-return-the-oslc-core-version-header-set-to-the-core-specification-with-which-the-representation-complies.x) (`MUST`)
   - **Observed:** `GET /oslc/catalog`, `GET /oslc/service_provider/{id}`, and `GET .../requirements` omit the `OSLC-Core-Version` response header.
   - **Expected:** When returning an RDF response, the server MUST return `OSLC-Core-Version` (`2.0` or `3.0`).
   - **Source:** `src/lib.rs` (`ResponseInfo` responses for OSLC RDF endpoints)
   - **Repro:**
     ```bash
     curl -s -I -H "Accept: application/rdf+xml" \
       "https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/catalog"
     ```

2. **Invalid `rdf:XMLLiteral` lexical values in requirement titles** — Clause: [`Resource Shape — dcterms:title`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-shape.html#cc-dcterms-title-is-used-to-provide-a-summary-of-oslc-resourceshape-and-oslc-property-resources.-its-value-should-be-a-literal-of-type-rdf-xmlliteral-that-is-valid-content-for-an-xhtml-span-element.-if-the-value-contains-no-xml-markup-then-it-may-be-represented-as-a-plain-text-literal-or-xsd-string.x) (`SHOULD` / `MAY`, implemented incorrectly; Jena RIOT warnings ×25+)
   - **Observed:** ECSS clause titles containing angle brackets are emitted as invalid `rdf:XMLLiteral`, e.g. `dcterms:title "Clause A.2.1<8>a"^^rdf:XMLLiteral` (`<8>` is not well-formed XML). Jena RIOT emits `Lexical form 'Clause A.2.1<8>a' not valid for datatype XSD XMLLiteral`.
   - **Expected:** Either XML-escape text (`&lt;8&gt;`) when typing as `rdf:XMLLiteral` (valid XHTML `<span>` content), or emit plain `xsd:string` literals when no XML markup is present.
   - **Repro:**
     ```bash
     curl -s -H "Accept: text/turtle" \
       "https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/service_provider/ECSS-M-ST-10C-Rev.-1/requirements" | grep "<8>"
     ```

3. **Broken `oslc:resourceShape` URI returns HTTP 404** — Clauses: [`QUERY-1`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-a-query-capability-should-specify-exactly-one-oslc-resourceshape-and-that-shape-should-describe-the-query-result-container.x) (`SHOULD`), [`QUERY-2`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-the-resource-shape-referenced-by-oslc-resourceshape-must-declare-at-least-one-oslc-property-with-oslc-ismemberproperty-true-xsd-boolean-and-that-property-should-specify-exactly-one-oslc-valueshape-referencing-a-resource-shape-that-describes-the-referenced-members-of-that-container.x) (`MUST`), [`CORE-62`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-part-6-of-this-document-defines-the-mandatory-requirements-for-the-oslc-resource-shape-constraints-capability.-oslc-servers-should-support-resource-shapes-in-order-to-describe-oslc-server-managed-resources-and-validate-creation-and-update-requests.-oslc-servers-that-implement-resources-shapes-must-implement-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-part-6-of-this-multi-part-specification.x) (`MUST`)
   - **Observed:** `oslc:QueryCapability` declares `oslc:resourceShape <http://open-services.net/ns/rm/shapes/3.0#RequirementShape>`, which 301-redirects to `https://open-services.net/ns/rm/shapes/3.0` and returns **HTTP 404 Not Found** (`shape-discoverable` FAILED, `shape-properties-valid` CANTTELL).
   - **Expected:** `oslc:resourceShape` MUST dereference to a valid `oslc:ResourceShape` describing the query result container (with at least one `oslc:isMemberProperty "true"^^xsd:boolean` property).
   - **Source:** `src/lib.rs:563`
   - **Repro:**
     ```bash
     curl -i -L "http://open-services.net/ns/rm/shapes/3.0#RequirementShape"
     ```

4. **Compound `oslc.where` (`and`) query returns `oslc:totalCount = 0`** — Clauses: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MUST`), [`QUERY-20`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-a-space-character-may-be-used-to-delimit-the-binary_op-term-in-the-compound_term-term-to-improve-readability.x) (`compound_term`)
   - **Observed:** `SimplifiedQueryRdfXmlTests.validCompoundQueryContainsExpectedResource` failed (`Expected oslc:totalCount > 0`), whereas single equality (`dcterms:identifier="ECSS-M-ST-10_0010005"`) and `<` comparison queries succeeded.
   - **Expected:** Compound `oslc.where` clauses joined with `and` should evaluate and return matching requirements.

5. **Content negotiation gaps (`Accept` / `406` / Compact preview)** — Clauses: [`CORE-10`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-should-support-the-accept-header-and-whenever-possible-respond-with-one-of-the-content-types-requested-by-the-client.-when-the-accept-header-requests-an-unsupported-rdf-serialization-the-oslc-server-should-return-an-rdf-serialization-format-that-it-does-support-indicating-what-it-is-in-the-content-type-header.-if-the-server-gets-an-accept-header-for-some-non-rdf-content-type-say-atom-that-it-does-not-support-then-it-should-return-406-unacceptable.x) (`SHOULD`), [`RP-7`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#support_accept_header) (`MAY`), [`RP-8`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#x-compact-format) (`MUST`), [`RP-12`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/resource-preview.html#honor_prefer) (`MUST`)
   - **Observed:**
     - `Accept: application/x-oslc-compact+xml` returns `application/rdf+xml` (`FetchResourceTests.getValidResourceUsingCOMPACT` failed; Compact preview currently only activates on `?compact` query parameter in `src/lib.rs:912-980`).
     - `Accept: application/xml` returns `application/rdf+xml` (`getValidResourceUsingXml` failed).
     - `Accept: invalid/content-type` returns `200 OK` instead of `406 Not Acceptable` (`getResourceUsingInvalidContentType` failed; `negotiate_format` in `src/lib.rs:360-370` falls back to `text/turtle` for any unknown `Accept` value).
   - **Expected:** Return `406 Not Acceptable` for unsupported non-RDF `Accept` headers (`CORE-10`), and support `Prefer: return=representation; include="http://open-services.net/ns/core#PreferCompact"` (`RP-12`) and/or `Accept: application/x-oslc-compact+xml` (`RP-8`).

6. **`oslc:totalCount` serialized as plain string instead of `xsd:integer`** — Clause: [`ResponseInfoShape`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/core-shapes.html#ResponseInfoShape)
   - **Observed:** Query responses emit `oslc:totalCount "1"` (untyped `xsd:string`).
   - **Expected:** `oslc:totalCount` has `oslc:valueType xsd:integer` (`"1"^^xsd:integer`).

---

### P2 — Missing SHOULD Features

1. **Missing `dcterms:title` (and `dcterms:description`) on `oslc:ServiceProviderCatalog`** — Clause: [`ServiceProviderCatalogShape`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/core-shapes.html#ServiceProviderCatalogShape) (`catalog-has-title` FAILED)
   - **Observed:** `/oslc/catalog` has `0` `dcterms:title` and `0` `dcterms:description` properties.
   - **Expected:** Include `dcterms:title` on the `oslc:ServiceProviderCatalog` resource (e.g., `"StrictDoc OSLC Service Provider Catalog"`).
   - **Source:** `src/lib.rs:533-536`

---

### P3 — Missing MAY Features

1. **No `oslc:CreationFactory` declared** — Clause: [`DIS-13`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/discovery.html#creationFactoryResourceShape) (`MAY`; `sp-creation-factories-valid`: INAPPLICABLE) — expected for a read-only static StrictDoc worker.
2. **No Tracked Resource Set (TRS) endpoint** — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`; `trs-*`: INAPPLICABLE, `/oslc/trs` → 404).

---

## EARL 1.0 Conformance Report

- Generated file: `prototypes/oslc-cth-go/sample-reports-strictdoc/report.ttl` (to be embedded in `<details>` when filing the issue).

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `https://oslc-strictdoc-worker.andrew-c45.workers.dev/oslc/catalog` |
| **Target Codebase / Commit** | `berezovskyi/rust-rdf` @ `172fe08` (private repo) |
| **Timestamp (UTC)** | `2026-12-20T19:04:26Z` (Go CLI) / `2026-12-20T19:06:18Z` (Java suite) |
| **Test Suite(s)** | `oslc-cth-go` (Go prototype) + `lyo.testsuite` (Java / JUnit) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` (with untracked `prototypes/oslc-cth-go`) |
| **Test Environment** | Windows 11 amd64, Go `1.27.5` (`github.com/tggo/goRDFlib` @ `e9b11e2`), OpenJDK Temurin `25.0.5.1`, Maven `3.10.3` |
| **Authentication** | None (public read-only endpoint; no credentials used) |
