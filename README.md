# cue-schema-validator - WIP

A small Go service that loads **CUE** schemas, validates incoming **JSON** against them. Also outputs a custom **JSON UI schema** that can be used to dynamically render UI forms from those same schemas.

Project is WIP and primarily for learning and experimentation.

## Technologies / Learning

- **Go** + **Gin** (HTTP server + routing)
- **CUE** (`cuelang.org/go`) for schema authoring + unification-based validation
- **fsnotify** (hot-reloading `.cue` files during development)
- Breaking down and working with Cue objects in Golang using the API
- Learning how to map **CUE constraints** (enums, ranges, lists) to form controls

## Progress

- **POST `/` validates an “order” JSON payload**
  - Validates the “order” fields against the `#order` CUE definition.
  - Reads `product` from the order and validates `properties` against `#<product>`.
  - Returns the validated/filled order payload (including validated `properties`).
  - Supports `#output_properties` in a product schema to omit generated fields from validation input.
- **GET `/products` lists available product schemas**
  - Derived from all CUE definitions in `schemas/` except `#order`.
- **GET `/ui_schema` outputs a custom UI schema JSON**
  - Converts CUE field types/constraints into UI controls like `input` (text/number/checkbox) and `select`.
  - See `out.json` for an example payload.
- **Auto-reloads schemas on `.cue` changes**
  - Watches the `schemas/` directory and reloads definitions when files change.

## Running locally

```bash
go run .
```

Open `http://localhost:9000`.

Example requests:

```bash
curl -s http://localhost:9000/products | jq
```

```bash
curl -s http://localhost:9000/ui_schema | jq
```

```bash
curl -s -X POST http://localhost:9000 \
  -H 'Content-Type: application/json' \
  -d '{
    "title": "Example order",
    "description": "testing",
    "customer": "acme",
    "product": "foo",
    "properties": {
      "name": "hello",
      "foobar": "bar"
    }
  }' | jq
```

## Schemas

Schemas live in `schemas/` as CUE files in the `schemas` package.

- The service expects a root `#order` definition (see `schemas/order.cue`).
- Every other top-level definition (`#foo`, `#os_connectivity`, etc.) is treated as a **product schema**.
- The `product` field in the incoming order selects which product schema is used to validate `properties`.

## UI schema output

`GET /ui_schema` returns a JSON payload shaped like:

- `order`: fields for the order form, plus a `product` select with available products
- `products`: a list of product schemas, each with `product_name` and `properties`

Each field is described by a small object with keys like:

- `element`: `"input"` or `"select"`
- `type`: `"text"`, `"number"`, `"checkbox"` (for `input`)
- `options`: `[{ "value": "..." }]` (for `select`)
- `multiple`: `true` for multi-select lists
- `min` / `max`: number constraints (when derivable)

See `ui_schema/` for the conversion logic, and `out.json` for an example output.