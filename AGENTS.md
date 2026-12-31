# Agent notes

Daifuku is a pure Go, cgo-free terminal UI library. Follow `CONTRIBUTING.md` for build, test, license, and `go.mod` rules.

## Changelog

`CHANGELOG.md` is a running log in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. Keep the existing file and add to it.

- Every pull request that changes user-visible behavior, the public API, or notable project docs adds a bullet under `## [Unreleased]`, grouped as Added, Changed, Deprecated, Removed, Fixed, or Security.
- Keep earlier version sections. Newest release stays first.
- A release moves the Unreleased groups under a new `## [vX.Y.Z] - YYYY-MM-DD` heading, leaves `## [Unreleased]` in place (empty groups omitted), and updates the compare links at the bottom. Older versions stay in the file.
- No workflow or script currently generates `CHANGELOG.md`. If one is added later, it appends or moves Unreleased entries and keeps every earlier version.
