# Formatting

`format_media_type(type, params)` serializes like Go `mime.FormatMediaType`.

```tigr
from mime import Param, format_media_type

def main() -> None:
    print(format_media_type("Text/HTML", [Param("Charset", "utf-8")]))
    # text/html; charset=utf-8
    print(format_media_type("form-data", [Param("name", "file"), Param("filename", "a b.txt")]))
    # form-data; filename="a b.txt"; name=file
    print(format_media_type("attachment", [Param("filename", "café.txt")]))
    # attachment; filename*=utf-8''caf%C3%A9.txt

main()
```

- The type and the parameter names are lower-cased.
- Parameters are sorted by name, as Go does.
- A value is written as a token when possible, otherwise as a quoted string.
- A value with non-ASCII or control characters (other than tab) is written as RFC 2231 `name*=utf-8''...`.
- The result is `""` when the type or a parameter name is not a valid token.
- Repeated parameter names are not checked.

To keep the parameters in their own order (WHATWG serialization), use [`MediaType.to_string()`](parsing.md#mediatype) instead.

## Grammar helpers

| Function | Result |
|---|---|
| `is_token(s)` | True for a non-empty RFC 2045 token |
| `is_token_char(c)` | True for a token character; `c` is a code point (`int`) |
| `is_tspecial(c)` | True for an RFC 2045 `tspecials` character; `c` is a code point |
| `quote_value(value)` | the value in double quotes, with `\` and `"` escaped |

```tigr
from mime import is_token, quote_value

def main() -> None:
    print(is_token("utf-8"), is_token("a b"))    # True False
    print(quote_value("say \"hi\""))             # "say \"hi\""

main()
```
