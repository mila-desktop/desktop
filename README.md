<div align="center">
  <br />
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.png" />
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/logo-light.png" />
    <img alt="Mila" src=".github/assets/logo-light.png" width="152" />
  </picture>
  <br /><br />

  <h3>Native desktop anime client with Netflix-style design, torrent streaming and real-time WebGL 4K upscaling.</h3>

  <p>
    <a href="https://github.com/mila-desktop/desktop/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/mila-desktop/desktop/ci.yml?branch=main&label=CI&labelColor=161616" /></a>
    <a href="https://github.com/mila-desktop/desktop/releases/latest"><img alt="release" src="https://img.shields.io/github/v/release/mila-desktop/desktop?include_prereleases&label=release&labelColor=161616&color=8250df" /></a>
    <a href="https://github.com/mila-desktop/desktop/releases"><img alt="downloads" src="https://img.shields.io/github/downloads/mila-desktop/desktop/total?label=downloads&labelColor=161616&color=4c6ef5" /></a>
    <img alt="platforms" src="https://img.shields.io/badge/platforms-Windows%20%C2%B7%20Linux-2dd4bf?labelColor=161616" />
    <a href="https://github.com/mila-desktop/desktop/stargazers"><img alt="stars" src="https://img.shields.io/github/stars/mila-desktop/desktop?labelColor=161616&color=f5c542" /></a>
    <a href="https://github.com/mila-desktop/desktop/issues"><img alt="issues" src="https://img.shields.io/github/issues/mila-desktop/desktop?labelColor=161616&color=e5484d" /></a>
    <img alt="stack" src="https://img.shields.io/badge/stack-Go%20%C2%B7%20Wails%20%C2%B7%20Svelte%205-3ecf8e?labelColor=161616" />
  </p>

  <p>
    <a href="#preview">Preview</a> &bull;
    <a href="#features">Features</a> &bull;
    <a href="#architecture">Architecture</a> &bull;
    <a href="#install">Install</a> &bull;
    <a href="#building">Building</a> &bull;
    <a href="#localization">Localization</a> &bull;
    <a href="https://github.com/mila-desktop/desktop/releases">Releases</a>
  </p>
</div>

<br />

## Preview

<div align="center">
  <img src="images/showcase-stage.png" alt="Mila: Home, Anime Page and Only on Mila" width="100%" />
  <img src="images/showcase-deck.png" alt="Mila: My List, Player and Search" width="100%" />
</div>

## Features

- **Streaming & Torrents**: multi-source HLS/MP4 playback, local Go stream proxy (`/ext/stream`), dual-audio voiceover mixing, OP/ED skip markers, Picture-in-Picture, built-in torrent streaming (`anacrolix/torrent`).
- **4K Upscaling**: real-time WebGL2 [Anime4K](https://github.com/bloc97/Anime4K) CNN upscaler, one click in the player.
- **Watch Together**: synchronized rooms with host/everyone playback control, friend presence, invites and split-screen theater chat.
- **Library**: Continue Watching with progress, expandable Likes / Saved / History, full-screen search.
- **Discord Rich Presence**: current anime, episode art and timeline, with *Download Mila* and *Watch on Mila* buttons.
- **Localization**: `en`, `ru`, `uk`, `zh`. Titles, genres, descriptions and episodes follow the active language, with cached automatic translation as a fallback.

## Architecture

| Layer | What it does |
| --- | --- |
| `frontend/` | Svelte 5 UI and the `marlakit` component kit, HLS player, WebGL upscaler, i18n |
| `internal/server` | Local HTTP API and stream proxy used by the UI |
| `internal/torrent` | Torrent streaming engine |
| `internal/anime`, `aniliberty`, `shikimori`, `aniskip` | Catalog, metadata and skip-marker providers |
| `internal/cloud`, `cache` | Account sync and local cache |
| `internal/discordrpc` | Native Discord Rich Presence (Unix socket / Windows pipe) |
| `internal/updater`, `tray`, `protocol` | Auto-update, system tray, `mila://` links |

The native shell is [Wails v2](https://wails.io/): WebView2 on Windows, WebKitGTK on Linux.

## Install

Grab the latest build from the [Releases](https://github.com/mila-desktop/desktop/releases/latest) page.

| Platform | Package |
| --- | --- |
| Windows | `Mila-windows-amd64.exe` |
| Linux | `.deb`, Nix (`flake.nix`), generic tarball |

> [!NOTE]
> Mila is in alpha. Expect rough edges and report them in [Issues](https://github.com/mila-desktop/desktop/issues).

## Building

Requirements: Go 1.23+, Node 20+, [Wails v2](https://wails.io/docs/gettingstarted/installation). On Linux also `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`.

```sh
npm --prefix frontend install
wails dev      # live development
wails build    # -> build/bin/
```

Linux build tags: `-tags desktop,production,webkit2_41`.

## Localization

Strings live in `frontend/src/i18n/locales/{en,ru,uk,zh}.json`. Missing metadata translations are fetched through the local `/api/v1/translate` endpoint and cached.

## Contributing

Issues and pull requests are welcome. Run `npm --prefix frontend run check` and `go vet ./...` before opening a PR.
