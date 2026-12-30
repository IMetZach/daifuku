# Changelog

## Unreleased

- `ui.BarOptions` adds `Chosen` and `HasChosen`. `Options()` records the last activated item and `NewBar` restores it. The zero values leave nothing chosen, matching a freshly constructed bar.
- `widgets.Selector` reserves a one-column gutter for scroll arrows when the list can scroll and there is no frame, so arrows no longer cover the end of an item description. The boxed look is unchanged.
- `ui.Bar` getters: `Left`, `Middle`, `Right`, `Items`, `Style`, `ActiveSt`, `Disabled`, and `Options`. `Active` was already public. A caller can read the live segments, labels, highlight, and resolved styles and rebuild an identical bar after a theme change.
- `widgets.SelectorOptions.HideBox` skips the selector frame. The zero value keeps the current boxed look. With `HideBox` set, rows use the full plane width so the list can sit inside an already-framed modal.

## v0.6.0

- Additive modal, selector, file browser, and editing-key APIs.
