# Changelog — bindrunes

## v0.3.0 (2026-05-31)

### Added
- 3 new components: DataChart (Chart.js wrapper), FileUpload (drag-and-drop), RichTextEditor (ProseMirror markdown)
- 6 theme presets: Dracula, Akashic, Martian, Alchemy, Druidic, Obsidian
- `createTheme` composable for runtime theme switching with localStorage persistence
- `useChartTheme` utility for reading CSS tokens in Chart.js datasets
- Peer dependency: `chart.js` + `svelte-chartjs`
- Dependencies: `prosemirror-*` packages for rich text editing

### Changed
- Package renamed from `@thoth/ui` to `bindrunes`
- Starter template enriched with full token system, ambient backdrop, composables, and route patterns
- thoth-web simplified to consume template patterns

## v0.2.1 (2026-05-30)

### Added
- Full API documentation in README.md
- CHANGELOG tracking

## v0.2.0 (2026-04-01)

### Added
- 52 Svelte 5 components across foundation, forms, feedback, overlays, navigation, dashboard, sidebar
- 12 composables/utilities: createQuery, createMutation, createAuth, createForm, createI18n, createApiClient, createStorage, createEnv, RealtimeClient, createOmnibar, derivePageInfo, deriveOmnibarOptions
- 1 Svelte action: shortcut
- i18n system with pt-BR dictionary
- OKLCH-based design token system
- ~50 Vitest tests
- Dark/light theme via mode-watcher
- Validation via valibot
