# Port Interface Changes

**Branch**: `002-cobra-viper` | **Date**: 2026-02-05

---

## Modified Interfaces

### ConfigLoader (in `internal/core/usecases/ports.go`)

Current:
```go
type ConfigLoader interface {
    LoadConfig(ctx context.Context, projectRoot string) (*entities.ProjectConfig, error)
    SaveConfig(ctx context.Context, projectRoot string, config *entities.ProjectConfig) error
}
```

Updated (adds XDG-aware path resolution):
```go
type ConfigLoader interface {
    LoadConfig(ctx context.Context, projectRoot string) (*entities.ProjectConfig, error)
    SaveConfig(ctx context.Context, projectRoot string, config *entities.ProjectConfig) error
    LoadGlobalConfig(ctx context.Context) (*entities.ProjectConfig, error)
    SaveGlobalConfig(ctx context.Context, config *entities.ProjectConfig) error
}
```

### No changes to other existing ports

All 17 remaining interfaces in `ports.go` are unchanged. The Cobra migration only affects the CLI layer (`cmd/`, `main.go`) and the config adapter.

---

## New Interfaces

### PathResolver (new port in `internal/core/usecases/ports.go`)

```go
// PathResolver resolves XDG-compliant paths for application data.
type PathResolver interface {
    ConfigDir() string   // $XDG_CONFIG_HOME/ayida/ or ~/.config/ayida/
    DataDir() string     // $XDG_DATA_HOME/ayida/ or ~/.local/share/ayida/
    CacheDir() string    // $XDG_CACHE_HOME/ayida/ or ~/.cache/ayida/
    ConfigFile() string  // ConfigDir()/config.toml
    ThemesDir() string   // DataDir()/themes/
}
```

### ThemeLoader (new port in `internal/core/usecases/ports.go`)

```go
// ThemeLoader loads and lists available themes.
type ThemeLoader interface {
    LoadTheme(ctx context.Context, name string) (*entities.Theme, error)
    ListThemes(ctx context.Context) ([]string, error)
}
```

---

## Adapter Implementations

### `internal/adapters/config/paths.go` (new)

Implements `PathResolver` with XDG resolution logic:
- Checks `AYIDA_CONFIG_HOME` → `XDG_CONFIG_HOME/ayida/` → `~/.config/ayida/`
- Checks `XDG_DATA_HOME/ayida/` → `~/.local/share/ayida/`
- Checks `XDG_CACHE_HOME/ayida/` → `~/.cache/ayida/`
- Provides `EnsureDir()` for lazy directory creation

### `internal/adapters/config/loader.go` (modified)

Updated to:
- Accept `PathResolver` dependency
- Use Viper for TOML parsing instead of `BurntSushi/toml`
- Implement `LoadGlobalConfig` / `SaveGlobalConfig`
- Support `ReadInConfig` + `MergeInConfig` pattern

### `internal/adapters/config/theme.go` (new)

Implements `ThemeLoader`:
- Reads TOML theme files from `PathResolver.ThemesDir()`
- Lists available themes by scanning directory
