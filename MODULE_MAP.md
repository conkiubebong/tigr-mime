# Module map

## Capabilities

Distribution `tigr-mime` installs with `daomai install tigr-mime` and exposes `import mime`. No module dependencies.

| Capability | Public API | Source |
| --- | --- | --- |
| Go-compatible media type parse and format | `parse_media_type`, `format_media_type`, `MediaType`, `Param` | `mime/_params.tg` |
| WHATWG MIME parse | `parse_mime` | `mime/_whatwg.tg` |
| Extension tables | `types_for_extension`, `extensions_for_type`, `guess_type` | `mime/_guess.tg`, generated `mime/_table.tg` |
| Grammar and matching | `is_token`, `matches` | `mime/_grammar.tg`, `mime/__init__.tg` |

Verified targets: windows-x64 (interpreter and native).

## Dependencies

- No import edges outside the package.
