# tigr_mime

Media types for Tigr: two parsers (the Go-compatible RFC 2045/2183/2231 one and the WHATWG MIME Sniffing one), a formatter, and file extension tables with the reverse mapping. Pure Tigr, no dependencies. Verified on Windows x64.

## Install

```sh
daomai install tigr_mime
```

## Quick start

```tigr
from mime import guess_type, parse_media_type

def main() -> None:
    mt = parse_media_type("text/html; charset=utf-8")
    print(mt.essence(), mt.param("charset"))    # text/html utf-8
    print(guess_type("photo.JPG"))              # image/jpeg

main()
```

## Imports

| Import | Gives | Page |
|---|---|---|
| `mime` | `parse_media_type`, `parse_mime`, `MediaType`, `Param`, `matches` | [Parsing and matching](mime/docs/parsing.md) |
| `mime` | `format_media_type`, `quote_value` | [Formatting](mime/docs/formatting.md) |
| `mime` | `guess_type`, `extensions_for_type` and the other extension lookups | [File extensions](mime/docs/extensions.md) |

Full index: [mime/docs/README.md](mime/docs/README.md).

Licensed under [MIT](mime/LICENSE-MIT) or [Apache-2.0](mime/LICENSE-APACHE). The extension table data comes from mime_guess ([upstream licence](mime/LICENSE-UPSTREAM)); see [origin](mime/docs/development.md#origin).
