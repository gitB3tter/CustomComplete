# CustomComplete
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![SQLite](https://img.shields.io/badge/Database-SQLite-003B57?logo=sqlite&logoColor=white)](#configuration)

CustomComplete turns text into your own autocomplete engine. Upload, paste, or type text; it learns from it and suggests the next word or completes the one you're typing.
Go + SQLite, with a server-rendered Web-UI and a REST API.

> **v0.1 — Exploration / PoC:** Started as idea for a simple autocomplete tool, evolved iteratively into study and application of HTTP semantics, hypermedia, and single-source-of-truth API architecture in Go. The core pipeline is functional, expect rough edges.

## Features
- **Manage**: Create, patch, replace and delete texts
- **Process**: Background Worker builds up to 10-grams with live progress updates.
- **Suggest**:
  - Query ending mid-word → autocomplete
  - Query ending with whitespace/punctuation → next word

## Quick Start

### Prerequisites

- Go 1.26+
- Optional: CGo (see below)

### Run
```bash
git clone https://github.com/gitB3tter/CustomComplete
cd CustomComplete
go run ./cmd
```

you should see:
```
...
<date> <time> Server listening on :8080
```

### Browser UI

Open http://localhost:8080 in your browser

![CustomComplete demo: upload a text file, watch the progress bar, then type and accept suggestions to build a sentence step-by-step](demo.gif)

### HTTP API Walkthrough

The API is hypertext-driven starting from `/`. Inspect `Link` headers or negotiate `application/linkset+json` to discover endpoints. Per-resource documentation (negotiated in `text/html` and `text/markdown`) and JSON Schemas are linked via `rel="describedby"`. An OpenAPI 3.1 spec is linked from `/` via `rel="service-desc"`.

<details>
<summary>
1. Discover the texts collection
</summary>

```http
HEAD / HTTP/1.1
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Allow: GET, HEAD, OPTIONS
Link: </docs/home>; rel="describedby"; title="Documentation", </docs/specs>; rel="describedby"; type="application/vnd.oai.openapi+json"; title="OpenAPI Specification", </texts>; rel="related"; title="Texts", </suggestions>; rel="search"; title="Suggestions", </docs>; rel="service-doc"; title="Documentation", </docs/specs>; rel="service-desc"; type="application/vnd.oai.openapi+json"; title="OpenAPI Specification"
```
</details>


<details>
<summary>
2. Discover the request URL, content-type and request shape
</summary>

```http
HEAD /texts HTTP/1.1
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Accept-Post: multipart/form-data
Allow: GET, HEAD, OPTIONS, POST
Cache-Control: no-cache
Link: </docs/texts>; rel="describedby"; title="Documentation", </docs/specs>; rel="describedby"; type="application/vnd.oai.openapi+json"; title="OpenAPI Specification", </texts/new>; rel="create-form"; type="text/html; charset=utf-8"; title="Add Text"
```
</details>

<details>
<summary>
3. Upload Text (Multipart)
</summary>

```http
POST /texts HTTP/1.1
Host: localhost:8080
Content-Type: multipart/form-data; boundary=----WebKitFormBoundaryXYZ
Prefer: return=minimal

----WebKitFormBoundaryXYZ
Content-Disposition: form-data; name="name"

Works of Shakespeare
----WebKitFormBoundaryXYZ
Content-Disposition: form-data; name="file"; filename="shakespeare.txt"
Content-Type: text/plain; charset=utf-8

The Complete Works of William Shakespeare

by William Shakespeare

...
```
```http
HTTP/1.1 201 Created
ETag: "<etag>"
Location: /texts/1
Link: </texts/1/status>; rel="status"; title="Status"
Preference-Applied: return=minimal
```
</details>

<details>
<summary>
4. Observe Progress of Text Processing
</summary>

```http
GET /texts/1/status HTTP/1.1
Accept: text/event-stream
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Content-Type: text/event-stream

event: status
data: processing

event: progress
data: 2

event: stage
data: Counting words and phrases

...

event: progress
data: 100

event: status
data: completed

event: done
data: Processing complete
```
</details>

<details>
<summary>
5. Fetch Suggestions
</summary>

Query parameter `text`:
- Ends in whitespace/punctuation → next-word prediction
- Ends in word rune → prefix autocomplete

<details>
<summary>
Next-Word Prediction (`text="to be "` → `to%20be%20`)
</summary>

```http
GET /suggestions?text=to%20be%20 HTTP/1.1
Accept: application/linkset+json
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Content-Type: application/linkset+json

{
    "linkset": [
        {
            "item": [
                {
                    "href": "/suggestions?text=to+be+a+",
                    "title": "a"
                },
                {
                    "href": "/suggestions?text=to+be+so+",
                    "title": "so"
                }
            ]
        }
    ]
}
```
</details>

<details>
<summary>
Prefix Autocomplete (`text="to be or not to be t"`)
</summary>

```http
GET /suggestions?text=to%20be%20or%20not%20to%20be%20t HTTP/1.1
Accept: application/linkset+json
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Content-Type: application/linkset+json

{
    "linkset": [
        {
            "item": [
                {
                    "href": "/suggestions?text=to+be+or+not+to+be+that+",
                    "title": "that"
                },
                {
                    "href": "/suggestions?text=to+be+or+not+to+be+the+",
                    "title": "the"
                }
            ]
        }
    ]
}
```
</details>
</details>

<details>
<summary>
6. Inspect Generated Documentation & OpenAPI Spec
</summary>

<details>
<summary>
Resource Documentation as Markdown (`GET /docs/texts`, `Accept: text/markdown`)
</summary>

```http
GET /docs/texts HTTP/1.1
Accept: text/markdown
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Content-Type: text/markdown

# Documentation: Texts

Upload and manage text files for autocomplete and next word suggestions

- **Allowed methods:** `/texts` — `GET, HEAD, OPTIONS, POST`

## Link-Relations

| Relation | Title | Description |
|---|---|---|
| `up` | [Home](/docs/home) | Root-URL, entrypoint and home page of the service |
| `create-form` | [Add Text](/docs/texts/create-form) | HTML form to upload or paste a new text |
...
```
</details>

<details>
<summary>
OpenAPI 3.1 Specification (`GET /docs/specs`, `Accept: application/vnd.oai.openapi+json`)
</summary>

```http
GET /docs/specs HTTP/1.1
Accept: application/vnd.oai.openapi+json
Host: localhost:8080
```
```http
HTTP/1.1 200 OK
Content-Type: application/vnd.oai.openapi+json

{
  "openapi": "3.1.0",
  "info": {
    "title": "CustomComplete",
    "version": "0.1.0",
    "description": "Upload texts to get autocomplete and next word suggestions"
  },
  "paths": {
    "/texts": {
      "post": {
        "requestBody": {
          "required": true,
          "content": {
            "multipart/form-data": {
              "schema": { "$ref": "#/components/schemas/TextsCreate" }
            }
          }
        },
        ...
      },
      ...
    },
    ...
  }
}
```
</details>
</details>

*(examples truncated)*


## Design

- **Go & SQLite:** Built on the Go standard library and [httpkit](https://github.com/gitB3tter/httpkit) (HTTP semantics primitives extracted from this project: `mediatype`, `weblinking`, `conditional`, `prefer`, `routepath`). Uses any SQLite driver conforming to `database/sql` (configurable via build tags).

- **Content Negotiation:** Support for `text/html`, `text/markdown` (resource docs), `application/json`, and linksets (`application/linkset`, `application/linkset+json`).

- **HTTP Semantics:**
  - Conditional requests (`ETag` weak/strong, `If-None-Match` -> `304`, `If-Match` -> `412`/`428`)
  - partial metadata updates (`PATCH` `application/merge-patch+json`)
  - raw media replacement (`PUT`)
  - `Prefer` header support (`return=minimal/representation`, `handling=lenient/strict`)

- **Hypermedia:** Server-Driven Application State using established Web Linking Conventions and registered link relations.

- **Structured Errors:** Negotiated error responses across HTML error summaries, `application/problem+json` with validation extensions, and `text/plain`.

- **Progressive Enhancement:** Server-side rendered HTML working without JS (PRG), progressively enhanced with autonomous custom elements.

- **Async Worker Pipeline & Live Status:** Background n-gram processing with real-time progress via Server-Sent Events (`text/event-stream`) and JSON/HTML fallback polling.

- **Bilingual i18n:** Content-negotiated English and German responses (`Accept-Language` / `Content-Language`).

- **Self-documenting:** JSON Schemas, OpenAPI 3.1 and Documentation (HTML/Markdown) generated & served by the app itself.

## Architecture

Each resource package declares its routes and HTTP metadata — supported response types, accepted request bodies and constraints, path parameters, cache policy, `Prefer` support, and outgoing link relations — once as plain Go values (`internal/meta`). There is no IoC container, struct-tag DSL, reflection-based routing, or codegen step; `cmd/main.go` wires everything linearly at startup.

```mermaid
flowchart LR
    HP["httpkit/routepath\nPaths & Templates"] --> M["internal/meta\nResource Registry"]
    S["internal/schema\nGo-defined JSON Schemas"] --> M
    M --> V["Startup Verification\n of Meta + Mux"]
    M --> R["Runtime HTTP & Hypermedia\nMiddleware, Headers, Links"]
    M --> O["Machine Specs\nOpenAPI 3.1 + JSON Schema 2020-12"]
    M --> D["Human & Agent Docs\nPrebaked HTML + Markdown"]
```

From the merged `meta.Meta` registry, as single source of truth, four things are derived:

1. **Fail-fast startup verification:** `meta.MergeMeta` checks that every link target, target of unsafe requests, and DELETE fallback/redirect (for HTML) exist; `transport.Mux.Verify` verifies that registered routes match advertised capabilities and constraints, no unadvertised mutating routes exist, and every `DocPath`, `/docs`, `/docs/specs`, and schema `$id` resolves to a `GET` handler.
2. **Runtime HTTP & hypermedia:** `transport.Mux` wires `LimitBody`/`NoBody` middleware from metadata; handlers use `Meta.Must` (`meta.Instance`) to emit `Allow`, `Accept-Post`/`Accept-Patch`, `Vary`, `Cache-Control`, `Preference-Applied`, CORS `OPTIONS`, dynamic `Link` headers, RFC 8288 anchored breadcrumbs, and escape links in sequential, explicit control flow.
3. **Machine-readable specs:** Localized OpenAPI 3.1 (`/docs/specs`) and JSON Schema 2020-12 (`/docs/schemas/*`), including RFC 7396 merge-patch schemas derived from resource schemas (`AsMergePatch()`).
4. **Human- & agent-readable docs:** Prebaked, ETag-cached per-resource documentation negotiated in `text/html` and `text/markdown`.

**Starting points in the codebase:**
- [`cmd/main.go`](cmd/main.go) — linear startup, `MergeMeta`, route registration, and `Mux.Verify`
- [`httpkit`](https://github.com/gitB3tter/httpkit) — extracted HTTP semantics packages (`mediatype`, `weblinking`, `conditional`, `prefer`, `routepath`)
- [`internal/meta`](internal/meta) — single-source resource metadata and typed request helpers
- [`internal/transport/mux.go`](internal/transport/mux.go) — metadata-driven registration, body limits, and startup `Verify`
- [`internal/docs`](internal/docs) & [`internal/schema`](internal/schema) — generated HTML/Markdown docs, JSON Schemas, and OpenAPI 3.1
- [`internal/texts`](internal/texts) — main HTTP resource to create and manage texts
- [`internal/suggestions`](internal/suggestions) — autocomplete and next-word suggestions

## Configuration

### CLI Flags

```Bash
-addr=localhost:8080       # Bind address (default: :8080)
-workers=3                 # Number of background indexing workers (default: 2)
-db=my-filename.sqlite     # Path to SQLite database file (default: customcomplete.db)
-reset                     # Delete and recreate the database on startup
```

### SQLite Driver

Pure Go by default ([ncruces/go-sqlite3](https://github.com/ncruces/go-sqlite3))


| Driver | Build Tag | CGo | Ingestion Time |
|--------|-----|-----|----------------|
| ncruces (default) | — | no | ~2× |
| mattn | `-tags mattn` | yes | Baseline (1x) |
| modernc | `-tags modernc` | no | ~8× |
