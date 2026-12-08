# GridLogic

Visual block-based C# script studio and live ship simulator for Space Engineers Programmable Blocks.

GridLogic runs from a single frontend codebase (`src/`) across three distribution modes:

1. **Website**: Deployed automatically via GitHub Pages at [gridlogic.markmartinez.ca](https://gridlogic.markmartinez.ca).
2. **Portable Cross-Platform Executable**: Lightweight (~5–7 MB), zero-dependency single binary for Linux, Windows, and macOS (`amd64` and `arm64`).
3. **Native Desktop App**: Lightweight (~5–10 MB) Tauri v2 native window using each OS's built-in WebView with native file Save/Open dialogs and OS clipboard integration.

---

## 1. Website

Built with Vite (`vite-plugin-singlefile`) into `dist/index.html` and deployed automatically by [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml).

```bash
npm ci
npm run dev      # local dev server on http://localhost:5173
npm run build    # outputs single-file dist/index.html
npm run preview  # preview production build
```

---

## 2. Portable Cross-Platform Executable (`portable/`)

The portable binary embeds the exact production `dist/index.html` inside a self-contained Go HTTP launcher (`CGO_ENABLED=0`) that binds localhost (`127.0.0.1:48173` by default, keeping `localStorage` projects persistent across launches) and opens your browser or a standalone chromeless app window.

### Build Locally

Requires Go 1.22+ and Node.js 22+:

```bash
# Build for your current OS/architecture into release/portable/
npm run build:portable

# Cross-compile for all 6 platforms + SHA256SUMS.txt
npm run build:portable:all
```

Generated targets:
- `gridlogic-linux-amd64`
- `gridlogic-linux-arm64`
- `gridlogic-windows-amd64.exe`
- `gridlogic-windows-arm64.exe`
- `gridlogic-darwin-amd64`
- `gridlogic-darwin-arm64`

### CLI Options

```text
gridlogic [flags]
  --app          Open in a standalone chromeless browser app window (Chrome/Edge/Brave/Chromium)
  --host string  Host interface to bind (default "127.0.0.1")
  --port int     TCP port to listen on; 0 selects an open port (default 48173)
  --no-open      Start the local server without launching a browser window
  --dist string  Load an external index.html instead of the embedded bundle
  --version      Print version and OS/architecture, then exit
```

If an instance of GridLogic is already listening on the default port (`48173`), running the executable again detects `/api/health`, opens the existing URL (unless `--no-open`), and exits cleanly. If an unrelated service holds `48173` and `--port` was not explicitly specified, it automatically falls back to an open ephemeral port.

---

## 3. Native Desktop App (`src-tauri/`)

Built with Tauri v2 (`src-tauri/`) over the same `dist/index.html` using native OS WebViews (WebView2 on Windows, WKWebView on macOS, WebKitGTK 4.1 on Linux) and native OS file/clipboard commands via `src/platform/host.ts`.

### Prerequisites

- Rust toolchain (`rustc` / `cargo`)
- Node.js 22+
- Platform WebView dependencies:
  - **Linux (Ubuntu/Debian)**:
    ```bash
    sudo apt-get install -y libwebkit2gtk-4.1-dev libgtk-3-dev libxdo-dev libayatana-appindicator3-dev librsvg2-dev patchelf
    ```
  - **Windows**: Microsoft Edge WebView2 (preinstalled on Windows 10/11) and MSVC build tools
  - **macOS**: Xcode Command Line Tools

### Run & Build

```bash
# Run desktop app in development mode with Vite HMR
npm run desktop:dev

# Build release executable and native OS bundles (.deb, .rpm, .AppImage, .msi, .exe, .dmg, .app)
npm run desktop:build
```

On Ubuntu 24.04, if AppImage bundling runs without FUSE or encounters `.relr.dyn` strip errors:

```bash
APPIMAGE_EXTRACT_AND_RUN=1 NO_STRIP=true npm run desktop:build
```

---

## Downloads & Automated Releases

Pre-built portable executables and native desktop installers for Windows, macOS, and Linux are published automatically on [GitHub Releases](https://github.com/RakkenTi/gridlogic/releases/latest).

[`.github/workflows/release.yml`](.github/workflows/release.yml) automatically builds, tests, and publishes/updates the GitHub Release whenever changes are pushed to `master`/`main`, a version tag (`v*`) is pushed, or the workflow is triggered manually (`workflow_dispatch`):
- All 6 portable cross-platform binaries (`linux`, `windows`, `darwin` × `amd64`, `arm64`)
- Native desktop executables and installers for Linux (`x64`), Windows (`x64`), and macOS (`arm64` & `x64`)
- Unified `SHA256SUMS.txt` checksums for every release asset

## Testing

Run all test suites locally:

```bash
npm test                                    # Frontend & platform adapter tests (Vitest)
(cd portable && go test -v -race ./...)     # Portable launcher unit tests (Go)
cargo test --manifest-path src-tauri/Cargo.toml  # Desktop command unit tests (Rust)
```
