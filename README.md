# GradleCache

Local Gradle Distribution Cache & Version Manager

## Overview

GradleCache manages Gradle distributions in a local cache, reducing duplicate downloads and enabling fast project switching. Perfect for developers working with multiple Gradle projects.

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
go install github.com/gradlecache/cli@latest
```

### Build from Source

```bash
git clone https://github.com/gradlecache/cli.git
cd cli
go build -o gradlecache
```

## Quick Start

```bash
# Install a Gradle version
gradlecache install 8.5

# List cached versions
gradlecache list

# Pre-cache for a project
gradlecache precache ./my-android-project

# Start proxy server
gradlecache proxy start

# Clean old versions
gradlecache clean older-than 90
```

## Commands

| Command | Description |
|---------|-------------|
| `gradlecache install [version]` | Install a Gradle version to cache |
| `gradlecache uninstall [version]` | Remove a Gradle version from cache |
| `gradlecache list` | List all cached versions |
| `gradlecache precache [path]` | Pre-cache Gradle for a project |
| `gradlecache proxy start` | Start the proxy server |
| `gradlecache clean all` | Remove all cached versions |
| `gradlecache cache status` | Show cache status |
| `gradlecache ci-export` | Export CI environment variables |

## Configuration

Configuration is stored in `~/.gradlecache/config.toml`:

```toml
[cache]
dir = "~/.gradlecache"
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
gradlecache ci-export --format github-actions

# Export for GitLab CI
gradlecache ci-export --format gitlab-ci

# Docker integration
gradlecache docker-init
```

## License

MIT
