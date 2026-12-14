# Changelog

Changes since the last release, grouped under `### Added`, `### Changed`,
`### Fixed` and `### Security`. `task release` publishes this section as the
release notes (annotation of the core tag and the GitHub release) and empties
it; notes of past releases live on the GitHub releases page.

## [Unreleased]

### Added

- `filestore/minio`: `Connect` takes options; `WithTLS(true)` talks to the
  store over HTTPS, which hosted stores (DigitalOcean Spaces, AWS S3) need.
  Without it the client stays on plain HTTP as before.
