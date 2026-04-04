# Go Cobra CLI Project

A Go CLI application using Cobra + Viper as the command/configuration backbone.

## Development Setup

```bash
# Build all platforms (linux/amd64, windows/amd64, darwin/arm64)
go run build.go

# Run linter
golangci-lint run ./...

# Auto-fix lint issues
golangci-lint run --fix ./...

# Format code
golangci-lint fmt ./...

```

> More details in skills `golang-build`, `golang-linter`.

## Tech Layers

- **Language**: Go (check `go.mod` for version — target Go 1.22+ for `range n` and Go 1.23+ for iterators)
- **CLI Framework**: `github.com/spf13/cobra` — commands, subcommands, flags, completions
- **Configuration**: `github.com/spf13/viper` — flags + env vars + config file with automatic layering
- **Flag Parsing**: `github.com/spf13/pflag` (bundled with Cobra)
- **Colored Output**: `github.com/fatih/color` — auto-disables when not a terminal
- **Table Output**: `github.com/olekukonze/tablewriter` or stdlib `text/tabwriter`
- **Interactive Prompts**: `github.com/charmbracelet/bubbletea` (when needed)
- **Version Injection**: `go build -ldflags "-X main.version=..."` from git tags
- **Distribution**: `goreleaser` for cross-platform release automation
- **Linting**: `golangci-lint` — see `.golangci.yml` for enabled linters

## Project Structure

```
<project-name>/
├── cmd/
│   └── <app-name>/
│       ├── main.go          # package main — only calls Execute(), nothing else
│       ├── root.go          # Root command + Viper init + PersistentPreRunE
│       ├── version.go       # "version" subcommand
│       ├── completion.go    # "completion" subcommand (bash/zsh/fish/powershell)
│       └── <command>.go     # one file per subcommand, added as the project grows
├── src/
│   └── <domain>/            # one package per concern, added as the project grows
├── build.go                 # Cross-platform build script (at repo root, NOT in cmd/)
├── .golangci.yml            # Linter config — source of truth for code quality
├── go.mod
└── go.sum
```

**Rule:** Commands in `cmd/<app-name>/` only parse flags and call `src/` packages. They NEVER contain business logic. Business logic lives in `src/`.

> More details in skills `golang-project-layout`, `golang-cli`.

## Code Standards

### Naming

| Element | Convention | Example |
| --- | --- | --- |
| Package | lowercase, single word | `server`, `database` |
| File | lowercase, underscores OK | `user_handler.go` |
| Exported name | UpperCamelCase | `ReadAll`, `HTTPClient` |
| Unexported | lowerCamelCase | `parseToken`, `userCount` |
| Interface | method name + `-er` | `Reader`, `Stringer` |
| Struct | MixedCaps noun | `Request`, `FileHeader` |
| Constant | MixedCaps (NOT ALL_CAPS) | `MaxRetries`, `DefaultTimeout` |
| Receiver | 1-2 letter abbreviation | `func (s *Server)`, `func (b *Buffer)` |
| Error variable | `Err` prefix | `ErrNotFound`, `ErrTimeout` |
| Error type | `Error` suffix | `PathError`, `SyntaxError` |
| Constructor | `New` (single type) or `NewTypeName` (multi) | `user.New()`, `http.NewRequest` |
| Boolean field | `is`/`has`/`can` prefix | `isReady`, `hasPermission` |
| Functional option | `With` + field name | `WithPort()`, `WithLogger()` |
| Enum zero value | `Unknown`/`Invalid` sentinel | `StatusUnknown` at iota 0 |
| Error string | fully lowercase, no punctuation | `"invalid message id"` |
| Acronym | all caps or all lower | `URL`, `HTTPServer`, `xmlParser` |

- NEVER use `ALL_CAPS` constants — Go uses `MixedCaps` for everything
- NEVER use underscores in identifiers (only `Test_SubcaseName` is acceptable)
- NEVER stutter: `http.Client` not `http.HTTPClient`, `user.New()` not `user.NewUser()`
- NEVER use `util`, `helper`, or `common` package names — name packages by what they provide

> More details in skill `golang-naming`.

### Function Design

- Functions SHOULD be short and focused — one function, one job
- Functions SHOULD have ≤4 parameters; beyond that use an options struct
- `context.Context` MUST be the first parameter when present
- Prefer early return for errors and edge cases — keep the happy path at minimal indentation
- Drop `else` when the `if` body ends with `return`/`break`/`continue`
- Extract complex conditions (3+ operands) into named booleans

```go
// Good — early return, no else, named condition
func process(data []byte) (*Result, error) {
    if len(data) == 0 {
        return nil, errors.New("empty data")
    }
    parsed, err := parse(data)
    if err != nil {
        return nil, fmt.Errorf("parsing: %w", err)
    }
    return transform(parsed), nil
}
```

> More details in skill `golang-code-style`.

### Comments

Comments are a last resort. If code needs a comment to be understood, the first instinct MUST be to rename or restructure — not to comment.

**Never comment** what the name already says:

```go
// Bad — restates the function name
// getUserByID returns a user by their ID
func getUserByID(ctx context.Context, id string) (*User, error) { ... }

// Bad — restates the assignment
// isActive checks whether the user is active
isActive := user.Status == StatusActive
```

**Only comment** magic numbers, non-obvious logic, intentional no-ops, and `TODO`/`FIXME`:

```go
// Good — explains why, not what
const retryWindow = 2 * time.Minute // upstream SLA allows up to ~1min delay; double for safety

// Good — prevents "this looks wrong" reads
select {
case <-done:
    return
default:
    // not ready yet — continue
}

// TODO: replace with streaming once the upstream API supports it
data, err := io.ReadAll(r)
```

Exported symbols MAY have a godoc comment — keep it one meaningful sentence, not a restatement of the name.

> More details in skill `golang-code-style`.

### Variable Declarations

- Use `:=` for non-zero values, `var` for zero-value initialization
- Always initialize slices and maps explicitly — nil maps panic on write, nil slices serialize to JSON `null`
- Always use field names in composite literals — positional fields break on reorder

```go
users := []User{}                     // not var users []User
m := map[string]int{}                 // not var m map[string]int
cfg := &Config{Addr: ":8080"}         // field names, always
```

> More details in skill `golang-code-style`.

### Interface Design

- Keep interfaces small: 1-3 methods
- Define interfaces where they are **consumed**, not where implemented
- Accept interfaces, return concrete structs — NEVER return interfaces from constructors
- Do not create interfaces prematurely — wait for 2+ implementations or a test mock need
- Verify interface satisfaction at compile time: `var _ MyInterface = (*MyType)(nil)`

> More details in skill `golang-structs-interfaces`.

## Cobra Command Patterns

### main.go — Minimal Entry Point

```go
// cmd/<app-name>/main.go
package main

import "os"

func main() {
    if err := Execute(); err != nil {
        os.Exit(1)
    }
}
```

### root.go — Root Command Setup

```go
// cmd/<app-name>/root.go
var rootCmd = &cobra.Command{
    Use:           "<app-name>",
    Short:         "One-line description",
    SilenceUsage:  true, // MUST be set — prevents dumping usage text on every error
    SilenceErrors: true, // MUST be set — lets you control error output format
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        return initConfig() // runs before every subcommand
    },
}

func Execute() error {
    return rootCmd.Execute()
}
```

**`SilenceUsage: true` and `SilenceErrors: true` MUST always be set on the root command.**

### Subcommand Registration

Each subcommand lives in its own file and registers itself in `init()`:

```go
// cmd/<app-name>/<command>.go
var myCmd = &cobra.Command{
    Use:   "<command>",
    Short: "One-line description of what this command does",
    RunE: func(cmd *cobra.Command, args []string) error {
        value := viper.GetString("<flag-name>")
        // delegate to src/ package — no business logic here
        return mypkg.Run(cmd.Context(), value)
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
    myCmd.Flags().StringP("<flag-name>", "f", "<default>", "description of the flag")
    viper.BindPFlag("<flag-name>", myCmd.Flags().Lookup("<flag-name>")) // MUST bind to Viper
}
```

### Command Groups

```go
rootCmd.AddGroup(&cobra.Group{ID: "management", Title: "Management Commands:"})
myCmd.GroupID = "management"
```

> More details in skill `golang-cli`.

## Flags & Configuration

### Persistent vs Local Flags

- **Persistent** flags are inherited by all subcommands (e.g., `--config`, `--log-level`)
- **Local** flags only apply to the command they are defined on (e.g., `--port`)

### Flag Constraints

```go
cmd.MarkFlagRequired("host")
cmd.MarkFlagsMutuallyExclusive("json", "yaml")
cmd.MarkFlagsOneRequired("output-file", "stdout")
```

### Always Bind Flags to Viper

Every configurable flag MUST be bound to Viper so it participates in the config precedence chain:

```go
myCmd.Flags().StringP("<flag-name>", "f", "<default>", "description of the flag")
viper.BindPFlag("<flag-name>", myCmd.Flags().Lookup("<flag-name>"))
```

### Viper Configuration Precedence (highest → lowest)

| Priority | Source | Example |
| --- | --- | --- |
| 1 | CLI flag | `--<flag-name> value` |
| 2 | Environment variable | `<APP-NAME>_<FLAG_NAME>=value` |
| 3 | Config file | `<flag-name>: value` in `.<app-name>.yaml` |
| 4 | Default (in code) | `myCmd.Flags().StringP("<flag-name>", "f", "<default>", ...)` |

### Viper Init in root.go

```go
func initConfig() error {
    viper.SetEnvPrefix("<APP-NAME>")                           // <APP-NAME>_<FLAG_NAME>
    viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))     // flag-name -> FLAG_NAME
    viper.AutomaticEnv()

    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        home, _ := os.UserHomeDir()
        viper.AddConfigPath(home)
        viper.AddConfigPath(".")
        viper.SetConfigName(".<app-name>")
        viper.SetConfigType("yaml")
    }

    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return fmt.Errorf("reading config: %w", err) // real error
        }
        // config file not found — that's fine, config is optional
    }
    return nil
}
```

### Example Config File (.<app-name>.yaml)

```yaml
log-level: info
<flag-name>: <value>
<section>:
  <key>: <value>
```

> More details in skill `golang-cli`.

## Argument Validation

Use Cobra's built-in validators for positional arguments:

| Validator | Description |
| --- | --- |
| `cobra.NoArgs` | Fails if any args are provided |
| `cobra.ExactArgs(n)` | Requires exactly n args |
| `cobra.MinimumNArgs(n)` | Requires at least n args |
| `cobra.MaximumNArgs(n)` | Allows at most n args |
| `cobra.RangeArgs(min, max)` | Requires between min and max args |
| `cobra.ExactValidArgs(n)` | Exactly n args, each must be in `ValidArgs` |

For custom validation, implement a function with signature `func(cmd *cobra.Command, args []string) error` and assign it to `cmd.Args`.

> More details in skill `golang-cli`.

## I/O Patterns

### stdout vs stderr — Non-Negotiable

- **stdout**: program output (data, results) — this is what gets piped to other programs
- **stderr**: logs, progress, errors, diagnostics — NEVER write these to stdout

```go
// Output data — pipeable
fmt.Fprintln(cmd.OutOrStdout(), result)

// Logs and errors — use slog, which writes to stderr
slog.Error("operation failed", "error", err)
slog.Info("server starting", "addr", addr)
```

Always use `cmd.OutOrStdout()` and `cmd.ErrOrStderr()` instead of `os.Stdout`/`os.Stderr` — this allows tests to capture output.

> More details in skill `golang-cli`.

### Machine-Readable Output

Support `--output` flag for scripting:

```go
myCmd.Flags().StringP("output", "o", "table", "output format (table|json|plain)")

// In RunE:
switch format {
case "json":
    return json.NewEncoder(cmd.OutOrStdout()).Encode(result)
case "plain":
    fmt.Fprintln(cmd.OutOrStdout(), result.ID)
default: // "table"
    w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
    fmt.Fprintln(w, "ID\tNAME\tSTATUS")
    fmt.Fprintf(w, "%s\t%s\t%s\n", result.ID, result.Name, result.Status)
    w.Flush()
}
```

### Exit Codes

Return errors from `RunE`; let `main()` handle `os.Exit`. NEVER call `os.Exit` inside `RunE`.

| Code | Meaning | When to Use |
| --- | --- | --- |
| 0 | Success | Operation completed normally |
| 1 | General error | Runtime failure |
| 2 | Usage error | Invalid flags or arguments |
| 64–78 | BSD sysexits | Specific error categories |
| 126 | Cannot execute | Permission denied |
| 127 | Command not found | Missing dependency |
| 130 | SIGINT | Terminated by Ctrl+C |

For custom exit codes, use a typed error:

```go
type ExitError struct {
    Code int
    Err  error
}
func (e *ExitError) Error() string { return e.Err.Error() }
func (e *ExitError) Unwrap() error { return e.Err }

// In main():
var exitErr *ExitError
if errors.As(err, &exitErr) {
    os.Exit(exitErr.Code)
}
os.Exit(1)
```

## Signal Handling

Use `signal.NotifyContext` — it propagates cancellation through `context.Context` to every downstream call:

```go
RunE: func(cmd *cobra.Command, args []string) error {
    ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    // Start long-running work here, passing ctx so it can be cancelled.
    // When SIGINT/SIGTERM arrives, ctx.Done() is closed and work should
    // shut down gracefully before this function returns.
    return doWork(ctx)
},
```

> More details in skill `golang-cli`.

## Shell Completions

Cobra generates completions for bash, zsh, fish, and PowerShell automatically. Add a `completion` subcommand:

```go
// cmd/<app-name>/completion.go
func init() {
    rootCmd.AddCommand(&cobra.Command{
        Use:       "completion [bash|zsh|fish|powershell]",
        Short:     "Generate shell completion script",
        Args:      cobra.ExactValidArgs(1),
        ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
        RunE: func(cmd *cobra.Command, args []string) error {
            switch args[0] {
            case "bash":
                return rootCmd.GenBashCompletionV2(os.Stdout, true)
            case "zsh":
                return rootCmd.GenZshCompletion(os.Stdout)
            case "fish":
                return rootCmd.GenFishCompletion(os.Stdout, true)
            case "powershell":
                return rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
            }
            return nil
        },
    })
}
```

Provide custom completions for flags with `RegisterFlagCompletionFunc`:

```go
myCmd.RegisterFlagCompletionFunc("<flag-name>", func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
    return []string{
        "option-a\tFirst option",
        "option-b\tSecond option",
        "option-c\tThird option",
    }, cobra.ShellCompDirectiveNoFileComp
})
```

> More details in skill `golang-cli`.

## Dependency Injection

Inject dependencies via constructors. Commands wire dependencies in `RunE` and delegate to `src/` packages. No global variables, no `init()` for service setup.

```go
// Good — explicit constructor injection, fully testable
type ServiceA struct {
    depA   DepA
    depB   DepB
    logger *slog.Logger
}

func NewServiceA(depA DepA, depB DepB, logger *slog.Logger) *ServiceA {
    return &ServiceA{depA: depA, depB: depB, logger: logger}
}

// Wiring in RunE (or in a dedicated wire.go / app.go in src/)
func runMyCmd(cmd *cobra.Command, args []string) error {
    logger := slog.Default()
    depA := pkgA.New(viper.GetString("<config-key-a>"))
    depB := pkgB.New(viper.GetString("<config-key-b>"))
    svc := myservice.NewServiceA(depA, depB, logger)
    return svc.Run(cmd.Context())
}
```

Rules:
- NEVER use package-level variables as services — pass through constructors
- NEVER use `init()` for service setup — initialize explicitly in `RunE` or a startup function
- NEVER pass a container/registry as a dependency — inject specific services only
- The dependency graph MUST be shallow — most services depend only on repositories and config

For 15+ services with cross-dependencies, consider `github.com/google/wire` (compile-time) or `go.uber.org/fx` (runtime lifecycle management).

> More details in skills `golang-dependency-injection`, `golang-structs-interfaces`.

## Design Patterns

### Functional Options (for constructors with many optional fields)

```go
type Option func(*Client)

func WithTimeout(d time.Duration) Option {
    return func(c *Client) { c.timeout = d }
}

func NewClient(addr string, opts ...Option) *Client {
    c := &Client{addr: addr, timeout: 5 * time.Second}
    for _, opt := range opts {
        opt(c)
    }
    return c
}
```

### Avoid `init()`

`init()` runs implicitly, cannot return errors, and makes tests unpredictable. The only acceptable use is registering side effects (e.g., `_ "github.com/lib/pq"`) and only in `main` or test packages. Use explicit constructors for everything else.

### Resource Management

`defer Close()` immediately after opening — never wait, never put it 50 lines later:

```go
f, err := os.Open(path)
if err != nil {
    return err
}
defer f.Close()
```

### Timeout Every External Call

```go
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()
resp, err := httpClient.Do(req.WithContext(ctx))
```

### Enums: Zero Value as Unknown

```go
type Status int
const (
    StatusUnknown  Status = iota // 0 — uninitialized sentinel
    StatusActive                 // 1
    StatusInactive               // 2
)
```

### Compile Regexp Once at Package Level

```go
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
```

> More details in skill `golang-design-patterns`.

## Testing Guidelines

### Testing CLI Commands

Test commands by executing them programmatically and capturing output into a buffer:

```go
func executeCommand(root *cobra.Command, args ...string) (string, error) {
    buf := new(bytes.Buffer)
    root.SetOut(buf)
    root.SetErr(buf)
    root.SetArgs(args)
    err := root.Execute()
    return buf.String(), err
}

func TestMyCommand(t *testing.T) {
    tests := []struct {
        name    string
        args    []string
        want    string
        wantErr bool
    }{
        {"default flag", []string{"<command>"}, "expected output\n", false},
        {"custom flag",  []string{"<command>", "--<flag-name>", "<value>"}, "other output\n", false},
        {"missing flag", []string{"<command>", "--<required-flag>", ""}, "", true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := executeCommand(rootCmd, tt.args...)
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
            }
            if !tt.wantErr && got != tt.want {
                t.Errorf("output = %q, want %q", got, tt.want)
            }
        })
    }
}
```

### Testing Business Logic

Inject mock implementations via interfaces; never depend on real databases or HTTP servers in unit tests:

```go
type MockDepA struct {
    items map[string]*Item
}

func (m *MockDepA) Find(ctx context.Context, id string) (*Item, error) {
    item, ok := m.items[id]
    if !ok {
        return nil, ErrNotFound
    }
    return item, nil
}

func TestServiceA_GetItem(t *testing.T) {
    svc := NewServiceA(&MockDepA{
        items: map[string]*Item{"1": {ID: "1", Name: "example"}},
    }, slog.Default())
    item, err := svc.GetItem(context.Background(), "1")
    // ...
}
```

### General Rules

- Co-locate `_test.go` files with the source they test
- Use `testdata/` subdirectory for fixtures
- Use table-driven tests with `t.Run()` — subtest names are **lowercase** (`"valid id"` not `"Valid ID"`)
- Always use `cmd.OutOrStdout()` in commands (not `os.Stdout`) — enables output capture in tests
- Use `-race` flag in CI: `go test -race ./...`

> More details in skill `golang-cli`.

## Linting

Every project MUST have a `.golangci.yml`. It is the source of truth for code quality.

```bash
golangci-lint run ./...          # run all configured linters
golangci-lint run --fix ./...    # auto-fix where possible
golangci-lint fmt ./...          # format (golangci-lint v2+)
golangci-lint run --verbose ./.. # debug timing and output
```

### Suppressing Warnings

`//nolint` directives MUST specify the linter name AND include a justification:

```go
// Good
//nolint:errcheck // fire-and-forget: sync error is not actionable
_ = logger.Sync()

// Bad — blanket suppression, no reason
//nolint
_ = logger.Sync()
```

Rules:
- NEVER suppress security linters (`bodyclose`, `sqlclosecheck`, `gosec`) without a compelling reason
- The `nolintlint` linter enforces that every `//nolint` has a name and reason

> More details in skill `golang-linter`.

## Build

Every project MUST have a `build.go` at the **repository root** (not inside `cmd/`):

```bash
go run build.go   # cross-compile for all target platforms
```

### Default Targets

| Platform | Enabled | Reason |
| --- | --- | --- |
| `linux/amd64` | Yes | Standard server target |
| `windows/amd64` | Yes | Windows desktop/server |
| `darwin/arm64` | Yes | Apple Silicon |

### Default Settings

| Setting | Default | Reason |
| --- | --- | --- |
| `CGO_ENABLED` | `0` | Fully static binary; required for cross-compilation |
| `-trimpath` | Recommended for release | Removes developer machine paths from binary |
| `-ldflags "-s -w"` | Recommended for release | Strips debug symbols (smaller binary) |

### Version Injection via ldflags

```go
// cmd/<app-name>/version.go
var version = "dev" // overridden at build time

var versionCmd = &cobra.Command{
    Use:   "version",
    Short: "Print version",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Fprintln(cmd.OutOrStdout(), version)
    },
}
```

```bash
# In build.go or goreleaser:
go build -ldflags "-X main.version=$(git describe --tags --always)" ./cmd/<app-name>
```

NEVER hardcode a version string — it falls out of sync with tags. Always inject at build time.

> More details in skill `golang-build`.

## Common Pitfalls to Avoid

### Cobra & CLI

| Mistake | Fix |
| --- | --- |
| `SilenceUsage` not set | Set `SilenceUsage: true` on root — full usage text on every error is noise |
| `SilenceErrors` not set | Set `SilenceErrors: true` — control error formatting yourself |
| Writing to `os.Stdout` directly | Use `cmd.OutOrStdout()` — tests can't capture `os.Stdout` |
| Calling `os.Exit()` inside `RunE` | Return an error from `RunE`; call `os.Exit` only in `main()` |
| Logging to stdout | stdout is for data — logs go to stderr via `slog` |
| Not binding flags to Viper | Flags not bound to Viper won't be settable via env vars or config file |
| Missing `viper.SetEnvPrefix` | Without a prefix, `PORT` collides with system env vars; use `<APP-NAME>_PORT` |
| Config file required | Ignore `viper.ConfigFileNotFoundError` — config file should be optional |
| Not using `PersistentPreRunE` | Config must initialize before any subcommand; `PersistentPreRunE` guarantees this |
| Hardcoded version string | Version drifts from tags; inject via `-ldflags "-X main.version=..."` at build time |
| No `--output` format flag | Scripts can't parse human-readable tables; support `json`/`table`/`plain` |
| Business logic in `cmd/` | Commands are wiring only — delegate to `src/` packages |
| No signal handling | Ctrl+C kills without cleanup; use `signal.NotifyContext` for graceful shutdown |

### Build

| Mistake | Fix |
| --- | --- |
| `build.go` inside `cmd/` | Keep it at the repository root — it builds the whole project |
| `CGO_ENABLED=1` without cross-compiler | Disable CGO or install the correct C toolchain per target |
| Multiple platforms without `_OS_ARCH` suffix | Simultaneous multi-platform builds overwrite each other's output |
| No `-trimpath` on release builds | Release binaries embed developer machine paths; always trim for releases |

### General Go

| Mistake | Fix |
| --- | --- |
| Global variables as services | Pass via constructors; never use package-level mutable state |
| `init()` for service setup | Initialize explicitly in `RunE` or a startup function |
| Nil map/slice in struct | Initialize explicitly: `map[string]int{}`, `[]T{}` |
| `ALL_CAPS` constants | Go uses `MixedCaps` — `MaxRetries` not `MAX_RETRIES` |
| Bare type assertion `x.(T)` | Always use comma-ok form: `v, ok := x.(T)` |
| Large interfaces (5+ methods) | Split into 1-3 method interfaces and compose |
| Returning interface from constructor | Return concrete structs — `func New() *Server` not `func New() Server` |

## Additional Resources

### Skills

- `golang-cli` — Cobra/Viper CLI patterns, flags, I/O, signal handling, testing
- `golang-build` — Cross-platform build script and CGO configuration
- `golang-code-style` — Formatting, control flow, function design rules
- `golang-dependency-injection` — DI patterns and library comparison (wire, dig, fx)
- `golang-design-patterns` — Functional options, constructors, resilience, architecture
- `golang-linter` — golangci-lint configuration, linter reference, nolint directives
- `golang-naming` — Identifier naming conventions across all Go constructs
- `golang-project-layout` — Directory structure, module naming, project initialization
- `golang-structs-interfaces` — Interface design, embedding, receivers, generics

### External References

- **Cobra documentation**: https://cobra.dev
- **Viper documentation**: https://github.com/spf13/viper
- **golangci-lint**: https://golangci-lint.run
- **goreleaser**: https://goreleaser.com
- **12-Factor App**: https://12factor.net — design principles for CLI services
- **Go Proverbs**: https://go-proverbs.github.io
