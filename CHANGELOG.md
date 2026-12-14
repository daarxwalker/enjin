# Changelog

Changes since the last release, grouped under `### Added`, `### Changed`,
`### Fixed` and `### Security`. `task release` publishes this section as the
release notes (annotation of the core tag and the GitHub release) and empties
it; notes of past releases live on the GitHub releases page.

## [Unreleased]

### Security

- Bump `golang.org/x/net` to v0.64.0 in every module that uses it (fixes
  GO-2026-7051 reported by govulncheck in `google`); `x/crypto`, `x/sync`,
  `x/sys` and `x/text` move to their latest releases with it.
