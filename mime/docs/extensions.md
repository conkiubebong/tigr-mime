# File extensions

The tables hold 1408 extensions, taken from mime_guess 2.0.5. They are parsed on the first lookup. Only the name is looked at; file contents are never read.

| Function | Result |
|---|---|
| `guess_type(path)` | the first media type for the file name, or `""` |
| `guess_type_or_octet_stream(path)` | the same, falling back to `application/octet-stream` |
| `types_for_extension(ext)` | all types of an extension, most prevalent first, or `[]` |
| `extensions_for_type(mime)` | all extensions of a type, or `[]` |
| `extension_of(path)` | the text after the last dot of the last path segment, or `""` |

```tigr
from mime import extension_of, extensions_for_type, guess_type, guess_type_or_octet_stream, types_for_extension

def main() -> None:
    print(guess_type("photo.JPG"))                        # image/jpeg
    print(guess_type_or_octet_stream("data.unknownext"))  # application/octet-stream
    print(types_for_extension(".md"))                     # ['text/markdown', 'text/x-markdown']
    print(extensions_for_type("text/markdown"))           # ['markdown', 'md']
    print(extension_of("dir/archive.tar.gz"))             # gz

main()
```

## Rules

- Lookups ignore case. `types_for_extension` accepts the extension with or without the leading dot.
- `extension_of` treats both `/` and `\` as path separators. It returns the extension as written, and a name such as `.gitignore` has the extension `gitignore`.
- `extensions_for_type` takes a bare type without parameters. To look up a header value, pass `parse_media_type(value).essence()`.
- `extensions_for_type` also accepts `type/*` and `*/*`. The result is then ordered by type name.

```tigr
from mime import extensions_for_type, parse_media_type

def main() -> None:
    header: str = "text/markdown; charset=utf-8"
    print(extensions_for_type(header))                                # []
    print(extensions_for_type(parse_media_type(header).essence()))    # ['markdown', 'md']
    print(len(extensions_for_type("image/*")) > 0)                    # True

main()
```
