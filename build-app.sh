#!/bin/bash
set -e

APP_NAME="WG YubiKey Manager"
BUNDLE_ID="ae.ilia.wg-yubikey-manager"
BUILD_DIR="build"
APP_DIR="$BUILD_DIR/$APP_NAME.app"

echo "Building binary..."
cd frontend && npm run build && cd ..
CGO_LDFLAGS="-framework UniformTypeIdentifiers" go build -tags production -o "$BUILD_DIR/wg-yubikey-manager" ./cmd/wg-yubikey-manager

echo "Creating .app bundle..."
rm -rf "$APP_DIR"
mkdir -p "$APP_DIR/Contents/MacOS"
mkdir -p "$APP_DIR/Contents/Resources"

cp "$BUILD_DIR/wg-yubikey-manager" "$APP_DIR/Contents/MacOS/wg-yubikey-manager"
cp resources/appicon.icns "$APP_DIR/Contents/Resources/appicon.icns"

cat > "$APP_DIR/Contents/Info.plist" << PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleExecutable</key>
    <string>wg-yubikey-manager</string>
    <key>CFBundleName</key>
    <string>WG YubiKey Manager</string>
    <key>CFBundleIdentifier</key>
    <string>${BUNDLE_ID}</string>
    <key>CFBundleVersion</key>
    <string>1.0.0</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
    <key>CFBundleIconFile</key>
    <string>appicon</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>LSMinimumSystemVersion</key>
    <string>12.0</string>
    <key>NSHighResolutionCapable</key>
    <true/>
    <key>LSUIElement</key>
    <false/>
</dict>
</plist>
PLIST

echo "✅ Built: $APP_DIR"
echo "To install: cp -r \"$APP_DIR\" /Applications/"
