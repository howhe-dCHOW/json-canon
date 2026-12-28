# Canonical form notes

This note records the form used by jcanon for webhook payload comparison. It is a local contract, not a claim of RFC 8785 compliance.

## Objects

Object members are emitted in bytewise lexicographic order of their UTF-8 keys. encoding/json performs that ordering when marshaling a map. Arrays retain input order. Duplicate keys are resolved by the decoder: the last occurrence wins.

## Numbers

Numbers are parsed with json.Number and rewritten as plain decimal text.

- A leading minus sign is kept only for non-zero values.
- Negative zero becomes `0`.
- Leading integer zeros are rejected.
- Trailing fractional zeros are removed.
- Exponents are expanded by moving the decimal point.
- Exponents outside -100000..100000 are rejected to bound allocation.

Examples:

| input | output |
| --- | --- |
| `1.0` | `1` |
| `1e3` | `1000` |
| `1.2300e2` | `123` |
| `0.0001` | `0.0001` |
| `-0` | `0` |

## Strings and limits

Strings are decoded and re-encoded with HTML escaping disabled. Non-ASCII text is emitted as UTF-8. The tool processes one top-level value and rejects trailing JSON tokens.

## Duplicate keys

The decoder keeps the last value for a repeated key. This matches common webhook parsers, but canonicalization is not a duplicate-detection pass.
