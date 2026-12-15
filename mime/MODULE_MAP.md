# Module map

## Capabilities

Distribution `tigr_mime` installs with `daomai install tigr_mime` and exposes `import mime`. No module dependencies.

| Capability | Public API | Source |
| --- | --- | --- |
| Go-compatible media type parse and format | `parse_media_type`, `format_media_type`, `MediaType`, `Param` | `mime/_params.tg` |
| WHATWG MIME parse | `parse_mime` | `mime/_whatwg.tg` |
| Extension tables | `types_for_extension`, `extensions_for_type`, `guess_type`, `guess_type_or_octet_stream`, `extension_of` | `mime/_guess.tg`, generated `mime/_table.tg` |
| Grammar and matching | `is_token`, `is_token_char`, `is_tspecial`, `quote_value`, `matches` | `mime/_grammar.tg`, `mime/_params.tg` (`quote_value`), `mime/__init__.tg` |

Verified targets: windows-x64 (interpreter and native).

## Dependencies

- No import edges outside the package.

## Documentation, tests and benchmarks

- `mime/docs/`: user documentation; [index](docs/README.md).
- `tests/`: run `tests/run_tests.ps1`; benchmark in `tests/benchmarks/`.
