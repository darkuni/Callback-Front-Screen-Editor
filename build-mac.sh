#!/bin/sh
# Builds a universal app in a disk image. Needs a Mac.
set -e
export CGO_ENABLED=1 GOOS=darwin MACOSX_DEPLOYMENT_TARGET=11.0
APP="dist/dmg/Callback Front Screen Editor.app"
BIN="$APP/Contents/MacOS/CallbackFrontScreenEditor"
rm -rf dist/dmg dist/*.dmg
mkdir -p "$APP/Contents/MacOS"
GOARCH=arm64 CC="clang -arch arm64" go build -trimpath -ldflags "-s -w" -o dist/mac-arm64 .
GOARCH=amd64 CC="clang -arch x86_64" go build -trimpath -ldflags "-s -w" -o dist/mac-amd64 .
lipo -create -output "$BIN" dist/mac-arm64 dist/mac-amd64
rm dist/mac-arm64 dist/mac-amd64
cat > "$APP/Contents/Info.plist" <<'P'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>Callback Front Screen Editor</string>
<key>CFBundleIdentifier</key><string>com.monroeworld.callback-front-screen-editor</string>
<key>CFBundleExecutable</key><string>CallbackFrontScreenEditor</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleShortVersionString</key><string>1.0.1</string>
<key>CFBundleVersion</key><string>2</string>
<key>LSMinimumSystemVersion</key><string>11.0</string>
<key>NSHighResolutionCapable</key><true/>
<key>NSLocalNetworkUsageDescription</key><string>Connects to your Callback phone over Wi-Fi.</string>
</dict></plist>
P
codesign --force --sign - "$APP"
codesign --verify --strict "$APP"
ln -s /Applications dist/dmg/Applications
hdiutil create -quiet -volname "Callback Front Screen Editor" -srcfolder dist/dmg -format UDZO dist/CallbackFrontScreenEditor-mac.dmg
rm -rf dist/dmg
