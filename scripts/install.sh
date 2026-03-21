#!/bin/bash
set -e

APP_BUNDLE="build/WG YubiKey Manager.app"
INSTALL_DIR="/Applications/WG YubiKey Manager.app"
LAUNCH_AGENT="$HOME/Library/LaunchAgents/ae.ilia.wg-yubikey-manager.plist"

echo "Installing to /Applications..."
rm -rf "$INSTALL_DIR"
cp -R "$APP_BUNDLE" "$INSTALL_DIR"

echo "Creating LaunchAgent for autostart..."
mkdir -p ~/Library/LaunchAgents
cat > "$LAUNCH_AGENT" << 'EOF'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>ae.ilia.wg-yubikey-manager</string>
    <key>Program</key>
    <string>/Applications/WG YubiKey Manager.app/Contents/MacOS/wg-yubikey-manager</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <false/>
    <key>ProcessType</key>
    <string>Interactive</string>
</dict>
</plist>
EOF

launchctl unload "$LAUNCH_AGENT" 2>/dev/null || true
launchctl load "$LAUNCH_AGENT"

echo "Installed and autostart enabled."
