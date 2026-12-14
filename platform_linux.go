//go:build linux

package main

import (
	"os"
	"path/filepath"
)

const milaFontconfigXML = `<?xml version="1.0"?>
<!DOCTYPE fontconfig SYSTEM "urn:fontconfig:fonts.dtd">
<fontconfig>
  <include ignore_missing="yes">/etc/fonts/fonts.conf</include>
  <match target="font">
    <edit name="antialias" mode="assign"><bool>true</bool></edit>
    <edit name="hinting" mode="assign"><bool>true</bool></edit>
    <edit name="autohint" mode="assign"><bool>false</bool></edit>
    <edit name="hintstyle" mode="assign"><const>hintslight</const></edit>
    <edit name="rgba" mode="assign"><const>rgb</const></edit>
    <edit name="lcdfilter" mode="assign"><const>lcddefault</const></edit>
  </match>
</fontconfig>
`

func initPlatform() {
	// Override aggressive Xft.hintfull on Linux hosts only within Mila and its WebKitWebProcess.
	if os.Getenv("FONTCONFIG_FILE") != "" {
		return
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil || cacheRoot == "" {
		return
	}
	fcDir := filepath.Join(cacheRoot, "mila", "fontconfig")
	if err := os.MkdirAll(fcDir, 0o755); err != nil {
		return
	}
	fcPath := filepath.Join(fcDir, "fonts.conf")
	if err := os.WriteFile(fcPath, []byte(milaFontconfigXML), 0o644); err != nil {
		return
	}
	_ = os.Setenv("FONTCONFIG_FILE", fcPath)
}
