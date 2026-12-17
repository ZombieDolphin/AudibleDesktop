# Changelog

## 0.3.9

- Added synchronized volume sliders and mute buttons to the full and minimized players.
- Preserved the application-specific mixer and existing settings.
- Added responsive volume layout and slider boundary tests.

## 0.3.7

- Always store runtime data under `%LOCALAPPDATA%\AudibleDesktop\data` by default.
- Removed the implicit development-workspace preference; the explicit `AUDIBLE_DESKTOP_HOME` override remains available.
- Added data path regression tests and documented optional manual profile migration. Existing data is not deleted or automatically moved.

## 0.3.6

- Restored a high-contrast play/pause glyph in the full Cloud Player in dark mode when playback state can be identified.
- Preserved the original player button, click target and accessibility labels.
- No change to audiobook playback or content protection.

## 0.3.5

- Removed the visible author label from the sidebar and tightened the footer spacing.
- Retained author attribution in About, the README and license notices.

## 0.3.4

- Added centered previous/next chapter, 30-second seek and play/pause controls to the minimized player.
- The native buttons use the official Cloud Player controls and are disabled when unavailable.
- Added adaptive mini-player layout, compact restore button, and transport bridge tests.

## 0.3.3

- Added project creator and maintainer credit: zombiedolphin.
- Added the MIT License and contributor/third-party notices.
- Added a localized About button and embedded license notices in the standalone executable.
- Included license and credits files in the Windows build artifacts.

## 0.3.2

- Capitalized the Audible wordmark and retained the smaller Desktop subtitle.
- Added English as the default native interface language and five selectable translations.
- Added persistent language preferences, with backward-compatible preference loading.
- Reorganized Options to accommodate the language selector without overlapping the mini-player at the minimum supported size.
- Preserved the existing Windows workspace profile and added a standard per-user data fallback for other machines.
- Added localization tests, build workflow and English project documentation.
