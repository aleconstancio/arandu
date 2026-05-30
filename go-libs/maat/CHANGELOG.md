# Changelog — go-libs/maat

## v0.1.0 (2026-05-30)

### Added
- Engine with 5-stage pipeline: retrieve → deduplicate → allocate → gate → render
- Blueprint system with Layer, Preamble, GroundingRule definitions
- `XMLRenderer` for assembling context as XML-tagged sections
- `StaticRetriever` for fixed knowledge (taxonomy, rules)
- `PostgresRetriever` for parameterized SQL-based context retrieval
- `HibridoSearchRetriever` for hybrid BM25 + keyword search on dossier files
- `RegexGate` pre-flight security gate (prompt injection detection)
- `PreFlightValidator` — checks security, required layers, budget adequacy
- `GroundingValidator` — post-flight citation anchor verification
- `Deduplicator` — 3-tier dedup (exact → hash → Jaccard similarity)
- `SimpleTokenCounter` and `TiktokenCounter` for token budgeting
- `Allocate()` — priority-weighted budget allocation algorithm
- `BlueprintFromYAML()` — load blueprints from YAML files
- `MemoryRetriever` — bridge to go-libs/memory module
- Full public API surface with 67 exported symbols

### Changed
- Initial release — no prior versioned releases

### Fixed
- All exported symbols now have Go doc comments (100% coverage)

### Security
- SQL injection prevented by construction (parameterized queries via `$N` placeholders)
- Prompt injection patterns detected via `DefaultInjectionPatterns` (10 regex patterns)
