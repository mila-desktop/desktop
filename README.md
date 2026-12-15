<div align="center">
  <br />
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/logo-dark.png" />
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/logo-light.png" />
    <img alt="Mila" src=".github/assets/logo-light.png" width="152" />
  </picture>
  <br /><br />
  <p>Native desktop anime client for Linux and Windows.</p>
  <p>
    <a href="https://github.com/mila-desktop/desktop/releases/latest">Download</a>
    &nbsp;·&nbsp;
    <a href="https://github.com/mila-desktop/desktop/releases">Releases</a>
    &nbsp;·&nbsp;
    <a href="https://github.com/mila-desktop/desktop/issues">Issues</a>
  </p>
  <br />
  <img src="images/showcase-stage.png" alt="Mila — Home, Anime Page & Only on Mila" width="100%" />
  <img src="images/showcase-deck.png" alt="Mila — My List, Player & Search" width="100%" />
</div>

<br />

**Mila** pairs a native **Go** runtime ([Wails v2](https://wails.io/)) with a custom **Svelte 5** interface (`marlakit`) in a Netflix-style dark design.

- **Streaming & Torrents** — Multi-source HLS/MP4 playback, local Go stream proxy (`/ext/stream`), dual-audio voiceover mixing, OP/ED skip markers, Picture-in-Picture, and built-in torrent streaming (`anacrolix/torrent`).
- **4K Upscaling** — Real-time WebGL2 [Anime4K](https://github.com/bloc97/Anime4K) CNN upscaler, toggled right from the player.
- **Watch Together** — Synchronized rooms with host/everyone playback control, friend presence, invites, and split-screen theater chat.
- **Library** — Continue Watching with progress, expandable Likes / Saved / History, and fast full-screen search.
- **Discord Rich Presence** — Shows the anime, episode art and timeline, with *Download Mila* and *Watch on Mila* buttons.
- **Localization** — `en`, `ru`, `uk`, `zh`. Anime titles, genres, descriptions and episodes follow the active language, with cached automatic translation as a fallback.

## Platforms

| Platform | Package |
| --- | --- |
| Windows | `Mila-windows-amd64.exe` |
| Linux | `.deb`, Nix, generic tarball |

## Build

```sh
npm --prefix frontend install
wails dev      # live development
wails build    # -> build/bin/
```
