# Audible Desktop

**Version 0.3.9 · Windows x64 · Unofficial Audible Canada desktop client**

Created and maintained by **zombiedolphin**. Released under the [MIT License](LICENSE).

A lightweight, portable native Windows application for listening to Audible through its own web player, with an adaptive dark interface and orange accents. It does not download, decrypt or redistribute audiobooks. An Audible account and internet connection are required for playback.

## Quick start

1. Download `AudibleDesktop.exe` from the release or use `release/AudibleDesktop.exe` included in this archive.
2. Close any older instance of Audible Desktop, then double-click the executable. You can copy it to your Desktop; no installer, compiler, or adjacent DLL is required if the installed WebView2 runtime is compatible.
3. Sign in to Audible in the embedded browser and open your library. Use **Options** to select your interface language, volume, startup page and website appearance. The **About** button shows project credits and license notices.

Requires Windows 10/11 x64 and Microsoft Edge WebView2 Runtime. WebView2 is not bundled; install the official Microsoft runtime if it is missing. The executable is not code-signed. The native app does not store your password separately: the WebView2 profile manages website sign-in and cookies.

## Features

- Adaptive window and website zoom, collapsible-width sidebar.
- Single-window audiobook player and a minimized player that preserves the active WebView.
- Centered mini-player transport controls: previous/next chapter, back/forward 30 seconds, and play/pause. Controls depend on the official player exposing its buttons; unavailable actions are disabled. Open the full player if needed.
- Application-specific volume and mute, separate from the Windows master volume; synchronized across Options, full player and mini-player.
- Startup page preference: last tab, home or library.
- Dark native shell; configurable website appearance. High-contrast play/pause glyph for the full Cloud Player in dark mode when its playback state is detectable.
- Six native interface languages, saved automatically: English (default), French, Spanish, Korean, Japanese, Simplified Chinese.

The language setting translates the native interface only. The embedded Audible Canada website is controlled by Audible; the app requests French for French and English for the other five languages. Audible may retain account-specific website language or redirect. Actual book titles are not translated.

## Data and portability

The executable is portable; the browser profile and preferences are persistent, not embedded in the executable. By default, the application always uses `%LOCALAPPDATA%\AudibleDesktop\data` for the current Windows user, regardless of the executable's location or any development workspace. To explicitly choose a different absolute directory, set `AUDIBLE_DESKTOP_HOME` to that directory before launching. Only one instance may use the profile at a time. Never commit the data directory, which can contain authenticated session cookies.

### Upgrading from an older profile location

Close all Audible Desktop instances first. If you want to retain your existing preferences and browser profile, copy the old `data` directory into `%LOCALAPPDATA%\AudibleDesktop\` before starting the new version, provided the destination does not already contain a profile. Keep the original as a backup until you have verified the new version. No automatic migration or deletion is performed. Audible may require you to sign in again.

## Build from source

Install Go 1.23.2 or a compatible newer Go release. The native application uses Windows APIs directly. No external Go modules or CGO toolchain are required. The checked-in `.syso` includes the app icon for Windows amd64.

In PowerShell, from the repository root:

```powershell
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'
$env:CGO_ENABLED = '0'
go test ./...
New-Item -ItemType Directory -Path release -Force | Out-Null
go build -trimpath -ldflags='-s -w -H=windowsgui' -o release/AudibleDesktop.exe .
```

On non-Windows hosts, run `go test ./...` with the native host defaults before cross-compiling. Run `node tests/mini-player.test.cjs` with Node.js 22 to exercise the simulated player DOM (Node is only needed for this development test). The GitHub Actions workflow builds a Windows executable and uploads it as a downloadable artifact. Source comments and repository documentation are in English.

### Repository layout

- `main_windows_amd64.go`: native window, WebView2 host, playback and audio mixer.
- `profile.go`: standard per-user data path and explicit override.
- `adaptive.go`: adaptive sidebar and zoom calculations.
- `mini.go`, `mini_player.js`: responsive transport layout and bridge to the official player buttons.
- `i18n.go`: language resources and storefront selection.
- `*_test.go`: automated layout and localization tests.
- `assets/` and `tools/icon/`: original icon and resource-generation helpers.
- `release/`: precompiled Windows executable and SHA-256 checksum.
- `.github/workflows/`: continuous integration build.
- `third_party/`: Go runtime license and patent notice.
- `LICENSE` and `AUTHORS.md`: project license and contributor credits.
- `notices.go`: embeds license notices in the portable executable.

## Validation and limitations

The release was cross-compiled for Windows x64; data path, adaptive sizing and localization unit tests ran on Linux; the mini-player bridge was tested with simulated player DOM fixtures. The full-player icon correction is tested with simulated DOM controls; live Audible rendering and actual player button dispatch are not verified on Windows. Windows UI, font rendering, login, protected Audible playback and live resizing have not been verified for this release. The native WebView2 host can use an official loader if present, otherwise it uses an installed runtime entry point that may change with WebView2 updates. DRM and playback remain handled by the Audible website and the runtime. The website's minimum layout width can still cause scrolling at extreme window sizes.

## Legal

Independent, unofficial client. Not affiliated with, endorsed by, or sponsored by Audible, Amazon, or Microsoft. Audible and related marks belong to their respective owners. Use the service subject to its terms. Original project code and assets are released under the MIT License, Copyright (c) 2026 zombiedolphin. See [LICENSE](LICENSE), [AUTHORS.md](AUTHORS.md), and `third_party/` for attribution and separate Go notices. These notices are also available from the app’s **About** button. The license does not grant rights to Audible trademarks, content, or the Microsoft WebView2 Runtime.
