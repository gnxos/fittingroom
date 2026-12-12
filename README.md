# Fitting Room

A Claude Code plugin that starts a local board for reviewing and redesigning a web app. This release (0.0.1) is the plugin foundation: it installs, starts a server on your machine, and shows its status. The review features come next.

## Install

In Claude Code:

    /plugin marketplace add gnxos/fittingroom
    /plugin install fitting-room@fittingroom

Needs Go 1.22 or newer (the wrapper `bin/fitting-room` builds the binary on first use), git, and the `claude` CLI.

## Use

Run `/fitting-room` in your project. Claude starts the board and tells you its address, for example `http://127.0.0.1:8890/`.

## Safety
The server listens on 127.0.0.1 only and refuses any request whose Host or Origin is not its own address. It sends nothing off your machine.

## Develop

    go vet ./... && go test ./...
    bin/fitting-room doctor
    bin/fitting-room serve --project .
