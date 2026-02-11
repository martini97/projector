# Projector

A lightweight CLI tool for managing project-specific configuration values with hierarchical lookup. Store key-value pairs scoped to directories and access them from anywhere in your project tree.

[![Go Version](https://img.shields.io/badge/go-1.25.6-blue.svg)](https://golang.org/)
[![Go Report Card](https://goreportcard.com/badge/github.com/martini97/projector)](https://goreportcard.com/report/github.com/martini97/projector)

## Overview

Projector solves the problem of managing project-specific settings, environment variables, and command aliases that vary across different projects. Store configurations once and have them automatically available when working in that directory or any of its subdirectories.

## Features

- **Hierarchical Configuration** - Values are looked up from the current directory up through parent directories
- **Four Core Operations**: `print`, `add`, `remove`, and `exec`
- **XDG Base Directory Compliance** - Configuration stored at `$XDG_CONFIG_HOME/projector/config.json`
- **Zero Dependencies** - Uses only Go standard library

## Installation

### Build from Source

```bash
# Clone the repository
git clone https://github.com/martini97/projector.git
cd projector

# Build the binary
make build

# Install to $HOME/.local/bin (or set custom PREFIX)
make install

# Or install to a custom location
make install PREFIX=/usr/local
```

### Uninstall

```bash
make uninstall
```

## Usage

### Commands

| Command | Alias | Description | Example |
|---------|-------|-------------|---------|
| `print` | `p` | Retrieve and display a value | `projector print mykey` |
| `add` | `a` | Store a key-value pair | `projector add mykey "my value"` |
| `remove` | `rm`, `r` | Delete a key | `projector remove mykey` |
| `exec` | `e` | Execute a stored command | `projector exec test` |

### Examples

```bash
# Add a key-value pair to current project
projector add api_url "https://api.example.com"

# Retrieve a value (searches from current dir up)
projector print api_url

# Store and execute a command
projector add test "go test ./..."
projector exec test

# Execute with additional arguments
projector exec test -v -run TestFoo

# Remove a key from current project
projector remove api_url
```

### Flags

- `-v` - Enable info-level logging
- `-vv` - Enable debug-level logging

## Configuration

Configuration is stored as JSON at `$XDG_CONFIG_HOME/projector/config.json` (defaults to `~/.config/projector/config.json` if `XDG_CONFIG_HOME` is not set).

### Configuration Format

```json
{
  "projector": {
    "/home/user/projects/webapp": {
      "api_url": "https://api.example.com",
      "test": "npm test"
    },
    "/home/user/projects/api": {
      "api_url": "https://api.internal.com",
      "test": "go test ./..."
    }
  }
}
```

### Hierarchical Lookup

When you retrieve a value, Projector searches from your current directory up through parent directories:

```
/home/user/projects/
├── webapp/          # projector print api_url → "https://api.example.com"
│   ├── src/
│   │   └── main.js  # projector print api_url → "https://api.example.com" (inherited)
│   └── package.json
└── api/
    └── main.go      # projector print api_url → "https://api.internal.com"
```

This allows you to set project-wide defaults while overriding at specific subdirectories.
