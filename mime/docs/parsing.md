# Parsing and matching

There are two parsers because the two worlds disagree on purpose: HTTP libraries in Go follow RFC 2045, browsers follow the fetch and MIME Sniffing algorithm. Pick the one that matches the peer.

| Function | Follows | Use for |
|---|---|---|
| `parse_media_type(text)` | Go `mime.ParseMediaType` | `Content-Type` and `Content-Disposition` headers, including RFC 2231 file names |
| `parse_mime(text)` | [WHATWG MIME Sniffing](https://mimesniff.spec.whatwg.org/) | behaving like a browser |

Both return a `MediaType` and report failure in its `ok` field.

```tigr
from mime import parse_media_type, parse_mime

def main() -> None:
    mt = parse_media_type("attachment; filename*=utf-8''caf%C3%A9.txt; size=3")
    print(mt.essence(), mt.param("filename"), mt.param("size"))    # attachment café.txt 3

    web = parse_mime("TEXT/HTML;Charset=\"gbk\"")
    print(web.to_string())                                         # text/html;charset=gbk

main()
```

## `parse_media_type`

- The type and the parameter names are lower-cased; values keep their case.
- A type without a slash is accepted (`attachment`, `inline`); `subtype` is then `""`.
- Values may be tokens or quoted strings.
- RFC 2231 `name*=` and `name*0=`, `name*1=`, ... are joined into `name`. An encoded value is used only when its charset is `utf-8` or `us-ascii`.
- A trailing `;` is ignored. A repeated parameter is allowed when both values are equal.

When `ok` is False, `error` holds the Go error text. The module exports each text as a constant:

| Constant | Text |
|---|---|
| `ERR_NO_MEDIA_TYPE` | `mime: no media type` |
| `ERR_NO_SLASH` | `mime: expected slash after first token` |
| `ERR_NO_TOKEN_AFTER_SLASH` | `mime: expected token after slash` |
| `ERR_UNEXPECTED_CONTENT` | `mime: unexpected content after media subtype` |
| `ERR_INVALID_PARAMETER` | `mime: invalid media parameter` |
| `ERR_DUPLICATE_PARAMETER` | `mime: duplicate parameter name` |

For `ERR_INVALID_PARAMETER` the type and subtype are kept, as Go keeps them. For the other errors they are empty.

```tigr
from mime import ERR_INVALID_PARAMETER, parse_media_type

def main() -> None:
    mt = parse_media_type("text/plain; charset")
    print(mt.ok)                                # False
    print(mt.essence())                         # text/plain
    print(mt.error == ERR_INVALID_PARAMETER)    # True

main()
```

## `parse_mime`

- Leading and trailing HTTP white space is removed.
- A slash is required.
- Type, subtype and parameter names are lower-cased.
- The first of a repeated parameter wins, and invalid parameters are dropped without failing the parse.

On failure `error` is `no slash`, `invalid type` or `invalid subtype`.

## `MediaType`

| Member | Result |
|---|---|
| `ok`, `error` | whether the parse succeeded, and why not |
| `type`, `subtype` | the two halves |
| `params` | ordered `list[Param]`; `Param` has `name` and `value` |
| `essence()` | `type/subtype`, or only the type when there is no subtype |
| `param(name)` | value, or `""` when absent; the name is case-insensitive |
| `has_param(name)` | tells an absent parameter from an empty one |
| `suffix()` | the part of the subtype after the last `+`, or `""` |
| `is_json()` | subtype `json` or suffix `json` |
| `is_xml()` | subtype `xml` or suffix `xml` |
| `is_text()` | top-level type `text` |
| `to_string()` | WHATWG serialization, parameters in stored order |

## Accept-style matching

`matches(pattern, candidate)` accepts `*/*` (or `*`), `type/*`, or an exact type. It ignores case and parameters, so `q` values are not interpreted.

```tigr
from mime import matches, parse_media_type

def main() -> None:
    print(matches("text/*", "text/html; charset=utf-8"))    # True
    print(matches("image/png", "image/gif"))                # False

    mt = parse_media_type("application/ld+json")
    print(mt.suffix(), mt.is_json())                        # json True

main()
```
