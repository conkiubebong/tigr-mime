# Troubleshooting

**`ok` is False.** Read `error`. [`parse_media_type`](parsing.md#parse_media_type) is strict about parameters; [`parse_mime`](parsing.md#parse_mime) drops bad ones instead. Do not rely on `params` of a failed parse.

**The interpreter stops with `trap: index out of range`.** Seen with DaoMai 0.2.7 (`daomai run`) in programs that use `essence()` of a `parse_media_type` result and then read `error`, for example `print(mt.ok, mt.essence())` followed by `print(mt.error)`. The same programs run correctly as a native build (`daomai build`).

**The two parsers give different results.** This is expected: they follow different standards. See [Parsing and matching](parsing.md).

**An RFC 2231 file name is missing.** Encoded values with a charset other than `utf-8` or `us-ascii` are not decoded. Bytes that are not valid UTF-8 become U+FFFD.

**`format_media_type` returns `""`.** The type or a parameter name is not a token, for example it contains a space.

**`extensions_for_type` returns `[]`.** Parameters in the argument prevent a match. Pass the bare type, as shown in [File extensions](extensions.md#rules).

**`guess_type` returns `""`.** The extension is unknown or the name has none. Use `guess_type_or_octet_stream` when a value is always needed.
