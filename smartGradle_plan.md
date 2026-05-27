# GradleCache - Local Gradle Distribution Cache & Version Manager

## Context

**Problem:** Developers working on multiple projects face significant overhead from downloading the same Gradle distribution versions repeatedly. Each project's Gradle wrapper downloads its own copy, leading to:

- **Duplicate downloads** - Same Gradle version downloaded across 10 projects = 10x bandwidth
- **Disk bloat** - `~/.gradle/wrapper/dists/` fills with redundant distributions
- **Slow project switching** - First build in a new project always slow
- **No sharing** - Teams can't share cached Gradle distributions
- **No version preview** - Can't test Gradle versions without committing to switch

**Solution:** A local proxy/cache system + CLI tool that manages Gradle distributions in a shared location, acts as a mirror, and provides version management similar to SDKMAN but optimized for Gradle.

**Target User:**
- Android developers with multiple projects
- Java/Kotlin backend teams
- CI/CD pipelines needing consistent Gradle caching
- Development teams wanting shared caches

---

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                         GradleCache CLI                             │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐               │
│  │ install │  │ cache   │  │ proxy   │  │ switch  │               │
│  └────┬────┘  └────┬────┘  └────┬────┘  └────┬────┘               │
└───────┼─────────────┼─────────────┼─────────────┼───────────────────┘
        │             │             │             │
        ▼             ▼             ▼             ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      Local Cache Store                              │
│  ┌──────────────────┐  ┌──────────────────┐  ┌─────────────────┐  │
│  │ Distribution     │  │ Version          │  │ Proxy           │  │
│  │ Cache            │  │ Registry         │  │ Server          │  │
│  │ (~/.gradlecache) │  │ (versions.json)  │  │ (port 8081)     │  │
│  └──────────────────┘  └──────────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────────────┘
        │
        ▼ (optional proxy mode)
┌─────────────────────────────────────────────────────────────────────┐
│                      Gradle Distribution                             │
│                    (downloads.gradle.org)                           │
└─────────────────────────────────────────────────────────────────────┘
```

---

## Tech Stack

| Layer | Technology | Why |
|-------|------------|-----|
| Language | Go | Single binary, fast, cross-platform, easy distribution |
| CLI Framework | Cobra | Standard Go CLI, good autocomplete support |
| Storage | JSON/SQLite | Simple version registry, no external DB needed |
| HTTP Server | Standard library | Lightweight proxy functionality |
| Config | TOML | Standard Go config format |

---

## Key Features

### 1. Centralized Cache
```bash
gradlecache install 8.5
gradlecache cache --list
gradlecache cache --size
```
All Gradle distributions stored in one location (`~/.gradlecache/distributions/`)

### 2. HTTP Proxy Mode
```bash
gradlecache proxy start
# Sets up local server at localhost:8081
# Gradle wrapper redirects to local cache
```
Gradle wrapper configured to download from proxy → cached on first request

### 3. Version Management
```bash
gradlecache list                           # Show installed versions
gradlecache install 8.5 --pre-cache       # Pre-download common versions
gradlecache uninstall 7.6                  # Remove old versions
gradlecache update                         # Update version registry
```

### 4. Pre-caching for Projects
```bash
gradlecache precache ./my-android-project
# Reads gradle-wrapper.properties, pre-caches all required versions
```

### 5. CI/CD Integration
```bash
gradlecache ci-export > .env
# Exports GRADLE_CACHE_URL for CI to use
```

### 6. Team Shared Cache
```bash
gradlecache serve --port 8081
# Team members point to shared server via GRADLE_USER_HOME config
```

---

## CLI Usage Examples

### First Time Setup

```bash
# Install GradleCache
curl -sSL https://gradlecache.dev/install.sh | sh

# Or via Go
go install github.com/gradlecache/cli@latest

# Configure Gradle wrapper to use proxy
gradlecache proxy setup

# Verify installation
gradlecache --version
✓ GradleCache v0.1.0
```

---

### Example 1: Installing and Using Gradle Versions

```bash
# Install a specific version
$ gradlecache install 8.5
✓ Downloaded Gradle 8.5 (145 MB)
✓ Cached at ~/.gradlecache/distributions/gradle-8.5-bin.zip
✓ Version registered in ~/.gradlecache/versions.json

# List all cached versions
$ gradlecache list
┌────────────────────────────────────────────────────────────────┐
│  GradleCache - Installed Versions                              │
├────────────────────────────────────────────────────────────────┤
│  8.7  │ ● │ (current)      │ 145 MB  │ 2024-03-15             │
│  8.5  │ ○ │                │ 145 MB  │ 2024-02-20             │
│  8.4  │ ○ │                │ 142 MB  │ 2024-01-10             │
│  7.6  │ ○ │                │ 138 MB  │ 2023-11-05             │
└────────────────────────────────────────────────────────────────┘

# Uninstall old version
$ gradlecache uninstall 7.6
✓ Removed Gradle 7.6 (freed 138 MB)
```

---

### Example 2: Proxy Mode for Project Development

```bash
# Start proxy server
$ gradlecache proxy start
✓ Proxy server running at http://localhost:8081
✓ Caching all Gradle downloads

# Now when you run ./gradlew in any project:
$ cd ~/projects/my-android-app
$ ./gradlew build
# Gradle downloads 8.5 through proxy → cached
# Next developer gets it from cache instantly

# Check cache status
$ gradlecache cache --status
┌────────────────────────────────────────────────────────────────┐
│  Cache Status                                                   │
├────────────────────────────────────────────────────────────────┤
│  Server:      http://localhost:8081                            │
│  Total:       4 versions │ 567 MB                              │
│  Hit Rate:    87%                                              │
│  Last Clean:  2 days ago                                       │
└────────────────────────────────────────────────────────────────┘
```

---

### Example 3: Pre-caching for New Projects

```bash
# Before cloning a repo, pre-cache its Gradle versions
$ gradlecache precache git@github.com:owner/repo.git
✓ Detected gradle-wrapper.properties
✓ Requires Gradle 8.5, 8.4
✓ Downloading...

# Or from local project
$ cd ~/projects/new-project
$ gradlecache precache .
✓ Detected gradle-wrapper.properties
✓ Pre-cached Gradle 8.5 (145 MB)

# Now run first build - it's fast!
$ ./gradlew assembleDebug
✓ Using cached Gradle 8.5
✓ Build completed in 12s (vs usual 45s for cold start)
```

---

### Example 4: CI/CD Integration

```bash
# In your CI pipeline
$ gradlecache ci-export
export GRADLE_CACHE_URL=http://cache-server:8081
export GRADLE_USER_HOME=/tmp/gradle-cache

# Or Docker integration
$ gradlecache docker-init > Dockerfile.append
# Adds volume mount for shared cache

# Team shared cache (in docker-compose.yml)
version: '3.8'
services:
  gradle-cache:
    image: gradlecache/server:latest
    ports:
      - "8081:8081"
    volumes:
      - gradle-cache:/root/.gradlecache
```

---

### Example 5: Managing Cache Size

```bash
# Check cache size
$ gradlecache cache --size
Total: 1.2 GB │ 12 versions │ 156 downloads

# Clean old unused versions
$ gradlecache clean --older-than 90d
✓ Removed 3 versions not used in 90 days (412 MB freed)

# Keep only recent versions
$ gradlecache clean --keep 5
✓ Kept 5 most recent versions

# Full clean
$ gradlecache clean --all
⚠ This will remove all cached Gradle distributions
Continue? [y/N]
✓ Cache cleared (freed 1.2 GB)
```

---

### Example 6: Team/Organization Shared Cache

```bash
# Start server for team
$ gradlecache serve --host 0.0.0.0 --port 8081 --max-size 10GB
✓ Server running at http://team-cache.internal:8081

# Team members configure in gradle.properties
# ~/.gradlecache/config.toml
[proxy]
enabled = true
url = "http://team-cache.internal:8081"

# Now team shares the same Gradle cache
$ ./gradlew build  # Downloads through team cache
✓ Cached by team-mate 2 hours ago
```

---

## CLI Command Reference

```bash
gradlecache --help
Commands:
  install       Install a Gradle version to cache
  uninstall     Remove a Gradle version from cache
  list          List all cached Gradle versions
  update        Update version registry
  precache      Pre-cache Gradle versions for a project
  proxy         Manage proxy server
  serve         Start shared cache server
  cache         Manage cache (size, clean, status)
  config        View/modify configuration
  ci-export     Export CI environment variables
  docker-init   Generate Docker integration
  completions   Generate shell completions
  version       Show GradleCache version
  help          Show help for any command
```

---

## Implementation Phases

### Phase 1: Core CLI & Cache Management (Week 1)

**Files to create:**
- `cmd/root.go` — CLI entry point with Cobra
- `cmd/install.go` — Download and cache Gradle versions
- `cmd/list.go` — List cached versions
- `cmd/uninstall.go` — Remove cached versions
- `internal/cache/store.go` — Cache storage management
- `internal/distro/downloader.go` — Gradle distribution downloader

**Commands to implement:**
```bash
gradlecache install 8.5
gradlecache list
gradlecache uninstall 8.5
gradlecache --version
```

**Deliverable:** Working CLI with install/list/uninstall functionality

---

### Phase 2: Proxy Server (Week 2)

**Files to create:**
- `cmd/proxy.go` — Proxy server commands
- `cmd/serve.go` — Shared server commands
- `internal/proxy/server.go` — HTTP proxy implementation
- `internal/proxy/handler.go` — Request routing & caching

**Commands to implement:**
```bash
gradlecache proxy start
gradlecache proxy stop
gradlecache proxy status
gradlecache serve --port 8081
```

**Deliverable:** Working proxy that intercepts and caches Gradle downloads

---

### Phase 3: Project Pre-caching (Week 2)

**Files to create:**
- `cmd/precache.go` — Pre-caching commands
- `internal/wrapper/parser.go` — Parse gradle-wrapper.properties
- `internal/wrapper/detector.go` — Detect project Gradle requirements

**Commands to implement:**
```bash
gradlecache precache ./my-project
gradlecache precache git@github.com:org/repo.git
```

**Deliverable:** Can pre-cache Gradle versions from project directories

---

### Phase 4: Configuration & CI Integration (Week 3)

**Files to create:**
- `cmd/config.go` — Configuration management
- `cmd/ci.go` — CI export commands
- `internal/config/loader.go` — Config file handling
- `internal/ci/generator.go` — Generate CI configs

**Commands to implement:**
```bash
gradlecache config show
gradlecache ci-export
gradlecache docker-init
gradlecache completions bash
```

**Deliverable:** Configuration system and CI integration

---

### Phase 5: Cache Management (Week 3)

**Files to create:**
- `cmd/cache.go` — Cache management commands
- `internal/cache/cleaner.go` — Cleanup logic
- `internal/cache/stats.go` — Statistics tracking

**Commands to implement:**
```bash
gradlecache cache --size
gradlecache cache --status
gradlecache clean --older-than 90d
gradlecache clean --keep 5
```

**Deliverable:** Cache size management and cleanup

---

### Phase 6: Documentation & Release (Week 4)

**Deliverables:**
- README with quick start guide
- Installation scripts (Linux, macOS, Windows)
- Docker image for server mode
- Website with documentation
- Shell completions for bash/zsh/fish

---

## Project Structure

```
gradlecache/
├── cmd/
│   ├── root.go           # CLI root command
│   ├── install.go        # gradlecache install
│   ├── uninstall.go      # gradlecache uninstall
│   ├── list.go           # gradlecache list
│   ├── precache.go       # gradlecache precache
│   ├── proxy.go          # gradlecache proxy
│   ├── serve.go          # gradlecache serve
│   ├── cache.go          # gradlecache cache
│   ├── config.go         # gradlecache config
│   ├── ci.go             # gradlecache ci-export
│   └── completions.go    # Shell completions
├── internal/
│   ├── cache/
│   │   ├── store.go      # Cache storage
│   │   ├── cleaner.go     # Cleanup logic
│   │   └── stats.go      # Statistics
│   ├── distro/
│   │   ├── downloader.go # Download Gradle
│   │   └── verifier.go    # Verify checksums
│   ├── proxy/
│   │   ├── server.go     # HTTP proxy
│   │   └── handler.go    # Request handling
│   ├── wrapper/
│   │   ├── parser.go     # Parse wrapper props
│   │   └── detector.go   # Detect project info
│   └── config/
│       └── loader.go     # Config management
├── pkg/
│   └── version/
│       └── semver.go     # Version comparison
├── scripts/
│   ├── install.sh        # CLI install script
│   └── docker-init.sh    # Docker helper
├── Dockerfile            # Server Docker image
├── pyproject.toml        # (Go project, no Python needed)
├── main.go               # Entry point
├── go.mod
├── go.sum
└── README.md
```

---

## Dependencies

```go
// go.mod
module github.com/gradlecache/cli

go 1.21

require (
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.0
    github.com/Masterminds/semver/v3 v3.2.1
    github.com/charmbracelet/lipgloss v1.0.0
)
```

---

## Configuration

```toml
# ~/.gradlecache/config.toml

[cache]
dir = "~/.gradlecache"              # Cache directory
max_size_gb = 5                      # Max cache size (0 = unlimited)
auto_clean_days = 30                 # Auto-clean after N days unused

[proxy]
enabled = false                      # Enable proxy mode
port = 8081                          # Proxy server port
upstream = "https://services.gradle.org"  # Gradle distribution URL

[server]
enabled = false                      # Shared server mode
host = "0.0.0.0"                     # Bind address
port = 8081                          # Server port
max_connections = 50                 # Max concurrent downloads

[ci]
export_format = "env"                # env, github-actions, gitlab-ci
```

---

## Verification Plan

### Manual Testing
```bash
# 1. Install a Gradle version
gradlecache install 8.5
ls ~/.gradlecache/distributions/gradle-8.5-bin.zip

# 2. List cached versions
gradlecache list
# Should show 8.5

# 3. Start proxy
gradlecache proxy start
curl -I http://localhost:8081/gradle/8.5-bin.zip

# 4. Pre-cache a project
cd ~/my-android-project
gradlecache precache .
# Should detect and download required version

# 5. Clean cache
gradlecache clean --all
gradlecache cache --size
# Should show 0 bytes
```

### Automated Tests
```bash
# Unit tests
go test ./... -v

# Integration tests
./scripts/test-integration.sh
```

---

## Success Criteria

- [ ] `gradlecache install 8.5` downloads and caches Gradle
- [ ] `gradlecache list` shows all cached versions
- [ ] `gradlecache uninstall 8.5` removes cached version
- [ ] `gradlecache proxy start` starts working proxy server
- [ ] Proxy caches downloads and serves from cache
- [ ] `gradlecache precache ./project` detects wrapper requirements
- [ ] `gradlecache clean --all` clears cache
- [ ] CI export generates valid environment variables
- [ ] Docker image runs successfully
- [ ] All tests pass
- [ ] README with quick start guide

---

## Competitive Analysis

| Tool | Cache Gradle | Proxy Mode | CLI | Shared Cache | Free |
|------|-------------|-----------|-----|-------------|------|
| SDKMAN | ❌ | ❌ | ✅ | ❌ | ✅ |
| Gradle Wrapper | ❌ | ❌ | ❌ | ❌ | ✅ |
| Gradle Build Cache | Task output | ❌ | ❌ | Enterprise | Partial |
| **GradleCache** | ✅ | ✅ | ✅ | ✅ | ✅ |

---

## Revenue Model

| Tier | Price | Features |
|------|-------|----------|
| **Free** | $0 | Local cache, proxy, precache |
| **Team** | $5/mo | Shared server, team dashboard, usage stats |
| **Enterprise** | $15/mo | Multi-region, SSO, priority support |

---

## Future Phases (Not MVP)

- Web dashboard for cache management
- Gradle version comparison (performance benchmarking)
- IDE plugins (IntelliJ, Android Studio)
- Gradle plugin for automatic proxy setup
- Cloud-hosted cache service
- Gradle version recommendation engine

---

## Estimated Timeline

| Phase | Time | Deliverable |
|-------|------|-------------|
| 1 | 1 week | Core CLI & cache management |
| 2 | 1 week | Proxy server |
| 3 | 1 week | Pre-caching & project detection |
| 4 | 1 week | Config & CI integration |
| 5 | 1 week | Cache management & cleanup |
| 6 | 1 week | Docs & release |
| **Total** | **6 weeks** | **Production-ready MVP** |

---

## Common Pitfalls to Avoid

1. **Don't over-engineer the proxy** — Simple HTTP caching is enough for MVP
2. **Don't store duplicate files** — Use checksums to detect already-cached versions
3. **Don't skip verification** — Always verify Gradle checksum after download
4. **Don't make it too complex** — CLI should be simple, one purpose per command
5. **Don't ignore Windows** — Support cross-platform from day 1

---

## Installation Scripts

### Linux/macOS
```bash
# One-liner install
curl -sSL https://gradlecache.dev/install.sh | sh

# Or via Homebrew (future)
brew install gradlecache
```

### Windows
```powershell
# PowerShell install
irm https://gradlecache.dev/install.ps1 | iex
```

---

*Last updated: 2026-05-27*