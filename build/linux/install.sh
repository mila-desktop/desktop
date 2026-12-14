#!/usr/bin/env sh
set -eu

REPO="mila-desktop/desktop"
BIN_DIR="${XDG_BIN_HOME:-$HOME/.local/bin}"
DATA_DIR="${XDG_DATA_HOME:-$HOME/.local/share}"
APPS_DIR="$DATA_DIR/applications"
ICON_DIR="$DATA_DIR/icons/hicolor/512x512/apps"
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" 2>/dev/null && pwd || pwd)

mkdir -p "$BIN_DIR" "$APPS_DIR" "$ICON_DIR"

TMP_DIR=""
cleanup() {
  if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}
trap cleanup EXIT

if [ -f "$SCRIPT_DIR/Mila" ]; then
  SOURCE_BIN="$SCRIPT_DIR/Mila"
  SOURCE_ICON="$SCRIPT_DIR/appicon.png"
elif [ -f "$SCRIPT_DIR/Mila-linux-amd64" ]; then
  SOURCE_BIN="$SCRIPT_DIR/Mila-linux-amd64"
  SOURCE_ICON="$SCRIPT_DIR/appicon.png"
else
  ARCH=$(uname -m)
  case "$ARCH" in
    x86_64|amd64) ASSET="Mila-linux-amd64" ;;
    *)
      echo "Unsupported architecture: $ARCH" >&2
      exit 1
      ;;
  esac

  TMP_DIR=$(mktemp -d)
  TAG="${MILA_VERSION:-}"
  if [ -n "$TAG" ]; then
    BASE_URL="https://github.com/$REPO/releases/download/$TAG"
  else
    BASE_URL="https://github.com/$REPO/releases/latest/download"
  fi

  echo "Downloading Mila ($ASSET)..."
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$BASE_URL/$ASSET" -o "$TMP_DIR/Mila"
    curl -fsSL "https://raw.githubusercontent.com/$REPO/main/build/appicon.png" -o "$TMP_DIR/appicon.png" || true
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$TMP_DIR/Mila" "$BASE_URL/$ASSET"
    wget -qO "$TMP_DIR/appicon.png" "https://raw.githubusercontent.com/$REPO/main/build/appicon.png" || true
  else
    echo "Neither curl nor wget is installed." >&2
    exit 1
  fi
  SOURCE_BIN="$TMP_DIR/Mila"
  SOURCE_ICON="$TMP_DIR/appicon.png"
fi

install -m 0755 "$SOURCE_BIN" "$BIN_DIR/Mila"
ln -sf "$BIN_DIR/Mila" "$BIN_DIR/mila"

if [ -n "${SOURCE_ICON:-}" ] && [ -f "$SOURCE_ICON" ]; then
  install -m 0644 "$SOURCE_ICON" "$ICON_DIR/mila.png"
fi

cat > "$APPS_DIR/mila.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Mila
Comment=Minimalist desktop anime streaming client
Exec="$BIN_DIR/Mila" %u
Icon=mila
Terminal=false
Categories=AudioVideo;Video;Player;
MimeType=x-scheme-handler/mila;
StartupWMClass=Mila
EOF

if command -v xdg-mime >/dev/null 2>&1; then
  xdg-mime default mila.desktop x-scheme-handler/mila >/dev/null 2>&1 || true
fi
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$APPS_DIR" >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -f -t "$DATA_DIR/icons/hicolor" >/dev/null 2>&1 || true
fi

echo "Installed Mila to $BIN_DIR/Mila"
case ":${PATH:-}:" in
  *":$BIN_DIR:"*) ;;
  *)
    echo "Note: add $BIN_DIR to your PATH (e.g. export PATH=\"\$HOME/.local/bin:\$PATH\")"
    ;;
esac
