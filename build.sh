#!/bin/sh
set -e
export CGO_ENABLED=0 GOARCH=amd64
GOOS=windows go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/CallbackFrontScreenEditor.exe .
GOOS=linux go build -trimpath -ldflags "-s -w" -o dist/CallbackFrontScreenEditor-linux .
GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o dist/CallbackFrontScreenEditor-linux-arm64 .
