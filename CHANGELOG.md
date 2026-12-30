# Changelog

## Unreleased

- `ui.Bar` getters: `Left`, `Middle`, `Right`, `Items`, `Style`, `ActiveSt`, `Disabled`, and `Options`. `Active` was already public. A caller can read the live segments, labels, highlight, and resolved styles and rebuild an identical bar after a theme change.
- `widgets.SelectorOptions.HideBox` skips the selector frame. The zero value keeps the current boxed look. With `HideBox` set, rows use the full plane width so the list can sit inside an already-framed modal.

## v0.6.0

- Additive modal, selector, file browser, and editing-key APIs.
