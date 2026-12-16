# Changelog

Changes since the last release, grouped under `### Added`, `### Changed`,
`### Fixed` and `### Security`. `task release` publishes this section as the
release notes (annotation of the core tag and the GitHub release) and empties
it; notes of past releases live on the GitHub releases page.

## [Unreleased]

### Added

- `mail/msgraph`: driver that sends from a Microsoft 365 mailbox through Microsoft
  Graph, with typed `SignInError` and `SendError` and a request size limit.
