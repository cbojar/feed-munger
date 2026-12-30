#!/bin/bash

export CGO_ENABLED=0

function linux_amd64() {
	export GOOS=linux
	export GOARCH=amd64
	export VERSION="${1}"

	go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o ./bin/feed-munger_linux-amd64
}

function linux_arm64() {
	export GOOS=linux
	export GOARCH=arm64
	export VERSION="${1}"

	go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o ./bin/feed-munger_linux-arm64
}

function linux_arm() {
    export GOOS=linux
    export GOARCH=arm
    export GOARM="${1}"
    export VERSION="${2}"

    go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o "./bin/feed-munger_linux-arm${GOARM}"
}

function windows_amd64() {
    export GOOS=windows
    export GOARCH=amd64
    export VERSION="${1}"

    go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o ./bin/feed-munger_windows-amd64.exe
}

function darwin_amd64() {
    export GOOS=darwin
    export GOARCH=amd64
    export VERSION="${1}"

    go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o ./bin/feed-munger_darwin-amd64
}

function darwin_arm64() {
    export GOOS=darwin
    export GOARCH=arm64
    export VERSION="${1}"

    go build ./... && \
	go build \
		-ldflags="-s -w -X github.com/cbojar/feed-manager/configuration.version=${VERSION}" \
		-o ./bin/feed-munger_darwin-arm64
}

mkdir -p ./bin

platform="${1}"
shift
arch="${1}"
shift

func_to_call="${platform}_${arch}"

case "${func_to_call}" in
linux_amd64) linux_amd64 "$@" ;;
linux_arm64) linux_arm64 "$@" ;;
linux_arm) linux_arm "$@" ;;
windows_amd64) windows_amd64 "$@" ;;
darwin_amd64) darwin_amd64 "$@" ;;
darwin_arm64) darwin_arm64 "$@" ;;
*)
	echo "Unrecognized platform or architecture: ${platform}/${arch}"
	exit 1
esac
