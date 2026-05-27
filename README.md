# SmartGradle

Local Gradle Distribution Cache & Version Manager

## Overview

SmartGradle manages Gradle distributions in a local cache, reducing duplicate downloads and enabling fast project switching. Perfect for developers working with multiple Gradle projects.

## Features

- **Centralized Cache**: All Gradle distributions stored in one location
- **HTTP Proxy Mode**: Automatically cache Gradle downloads
- **Version Management**: Install, list, and uninstall Gradle versions
- **Pre-caching**: Pre-download Gradle versions for projects
- **CI/CD Integration**: Export environment variables for CI pipelines
- **Team Shared Cache**: Serve cache to your team

## Installation

### Via Go

```bash
go install github.com/smartgradle/cli@latest
```

### Build from Source

```bash
git clone https://github.com/smartgradle/cli.git
cd cli
go build -o smartgradle
```

## Quick Start

```bash
# Install a Gradle version
smartgradle install 8.5

# List cached versions
smartgradle list

# Pre-cache for a project
smartgradle precache ./my-android-project

# Start proxy server
smartgradle proxy start

# Clean old versions
smartgradle clean older-than 90
```

## Commands

| Command | Description |
|---------|-------------|
| `smartgradle install [version]` | Install a Gradle version to cache |
| `smartgradle uninstall [version]` | Remove a Gradle version from cache |
| `smartgradle list` | List all cached versions |
| `smartgradle precache [path]` | Pre-cache Gradle for a project |
| `smartgradle proxy start` | Start the proxy server |
| `smartgradle clean all` | Remove all cached versions |
| `smartgradle cache status` | Show cache status |
| `smartgradle ci-export` | Export CI environment variables |

## Configuration

Configuration is stored in `~/.smartgradle/config.toml`:

```toml
[cache]
dir = "~/.smartgradle"
max_size_gb = 5
auto_clean_days = 30

[proxy]
enabled = false
port = 8081
upstream = "https://services.gradle.org"
```

## CI/CD Integration

```bash
# Export for GitHub Actions
smartgradle ci-export --format github-actions

# Export for GitLab CI
smartgradle ci-export --format gitlab-ci

# Docker integration
smartgradle docker-init
```

## License

MIT
