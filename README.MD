# TLS Chat Client

A simple command-line chat client written in Go that connects to a TLS server, sends messages from standard input, and prints messages received from the server.

## Features

- Connects to a TLS server using a configurable address
- Reads incoming messages concurrently
- Sends user input to the server
- Graceful exit with `/exit` command
- Uses goroutines for simultaneous read/write operations

## Requirements

- Go 1.20+ (or compatible version)
- A running TLS server

## Usage

### Build

```bash
go build -o chat-client
