# json-canon

A small Go command for deterministic JSON output. It parses one JSON value, sorts object keys lexicographically, and rewrites numbers into a plain decimal form without redundant zeros or exponents.

The form is intended for comparing webhook payloads and storing stable fixtures. It does not implement RFC 8785; strings are preserved as decoded by encoding/json and duplicate object keys follow the decoder's last-value rule.

```sh
go run . payload.json --out canonical.json
```

Run the checks with `go test ./...`.
