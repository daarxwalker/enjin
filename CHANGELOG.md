# Changelog

Changes since the last release, grouped under `### Added`, `### Changed`,
`### Fixed` and `### Security`. `task release` publishes this section as the
release notes (annotation of the core tag and the GitHub release) and empties
it; notes of past releases live on the GitHub releases page.

## [Unreleased]

### Added

- `session.Store.SetTTL` changes the session lifetime while the store serves
  requests, for a lifetime kept in the application's settings. New sessions
  get it at once, an existing session on its next request (cookie `Max-Age`
  and cache expiry). A ttl that is not positive returns
  `session.ErrInvalidTTL`. `session.Store.TTL` reports the current one.
- `cookie.Config.AttachTTL` writes the cookie with a `Max-Age` other than the
  configured TTL.
