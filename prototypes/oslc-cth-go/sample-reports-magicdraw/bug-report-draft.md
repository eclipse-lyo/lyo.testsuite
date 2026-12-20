# OSLC Conformance Audit: `oslc-adapter-magicdraw-sysml`

## Results Summary by Category

### Go CLI (`oslc-cth-go`) — 0.90 s
| Category | Passed | Failed | CantTell | Inapplicable |
|---|---:|---:|---:|---:|
| `catalog` | 9 | 1 | 0 | 0 |
| `service-provider` | 9 | 0 | 0 | 0 |
| `shape` | 0 | 1 | 1 | 0 |
| `trs` | 0 | 0 | 0 | 5 |
| **Total** | **18** | **2** | **1** | **5** |

---

## Prioritized Findings

> **Severity Rule:** Incorrectly implemented `SHOULD`/`MAY` features are prioritized at the same level as failed `MUST` requirements (**P1**).

### P1 — MUST Failures & Incorrectly Implemented SHOULD/MAY Features

1. **`GET /services/resourceShapes/referenceProperty` returns `HTTP 500 Server Error`** — Clauses: [`CORE-62`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-part-6-of-this-document-defines-the-mandatory-requirements-for-the-oslc-resource-shape-constraints-capability.-oslc-servers-should-support-resource-shapes-in-order-to-describe-oslc-server-managed-resources-and-validate-creation-and-update-requests.-oslc-servers-that-implement-resources-shapes-must-implement-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-part-6-of-this-multi-part-specification.x) (`MUST`), [`QUERY-1`](https://docs.oasis-open-projects.org/oslc-op/query/v3.0/os/oslc-query.html#cc-a-query-capability-should-specify-exactly-one-oslc-resourceshape-and-that-shape-should-describe-the-query-result-container.x) (`SHOULD`)
   - **Observed:** `oslc:ServiceProvider` (`SUV_Example`) advertises `oslc:resourceShape <http://localhost:8181/services/resourceShapes/referenceProperty>`, which returns **`HTTP/1.1 500 Server Error`** (`shape-discoverable` FAILED, `shape-properties-valid` CANTTELL).
   - **Expected:** Advertised `oslc:ResourceShape` URIs MUST dereference with `200 OK` to a valid `oslc:ResourceShape` RDF document.
   - **Repro:**
     ```bash
     curl -i -H "Accept: application/rdf+xml" "http://localhost:8181/services/resourceShapes/referenceProperty"
     ```

### P2 — Missing SHOULD Features

1. **No `text/turtle` RDF serialization support** — Clause: [`CORE-7`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-services-should-provide-and-accept-rdf-documents-in-turtle-format-identified-by-the-mime-type-text-turtle-and-in-json-ld-format-identified-by-the-mime-type-application-ld-json-representations-for-each-oslc-resource-for-compatibility-with-ldp-1.0.x) (`SHOULD`; `catalog-turtle-support` FAILED)
   - **Observed:** `GET /services/catalog/singleton` with `Accept: text/turtle` fails.
   - **Expected:** OSLC Services SHOULD provide and accept `text/turtle` (and `application/ld+json`) representations.
   - **Repro:**
     ```bash
     curl -i -H "Accept: text/turtle" "http://localhost:8181/services/catalog/singleton"
     ```

### P3 — Missing MAY Features

1. No Tracked Resource Set (TRS) endpoint (`trs-*`: INAPPLICABLE) — Clause: [`CORE-56`](https://docs.oasis-open-projects.org/oslc-op/core/v3.0/os/oslc-core.html#cc-oslc-servers-may-implement-any-of-the-capabilities-described-in-this-specification-and-if-a-capability-is-supported-all-of-the-mandatory-requirements-specified-in-the-normative-sections-of-the-multi-part-specification-elaborating-the-capability-must-be-implemented.x) (`MAY`).

---

## EARL 1.0 Conformance Report

- Generated file: `prototypes/oslc-cth-go/sample-reports-magicdraw/report.ttl`

---

## Test Run Metadata

| Field | Value |
|---|---|
| **Target Endpoint** | `http://localhost:8181/services/catalog/singleton` |
| **Target Codebase / Commit** | `eclipse-lyo/lyo.adapter-magicdraw` (`main` @ `dc13174`, PUBLIC) |
| **Timestamp (UTC)** | `2026-12-20T20:00:15Z` |
| **Test Suite(s)** | `oslc-cth-go` (Go) |
| **Test Suite Version** | `lyo-7.0.0.Beta3-19-gd648036` |
| **Test Environment** | Windows 11 amd64, Go `1.27.5`, OpenJDK Temurin `25.0.5.1`, Maven `3.10.3`, Jetty `12.0.16` (standalone fixture) |
| **Authentication** | None |
