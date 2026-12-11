# Style

Conventions used in this project. Follow them for new code; when touching old code, move it toward these rules.

## Naming

- Exported component types carry the component name, even when the package already says it: `discovery.DiscoveryServer`, `controls.ControlServer`. The package qualifier is not a substitute for a readable name.
- Config structs are `<Type>Config` (`DiscoveryServerConfig`, `ControlServerConfig`). Loader-specific inputs use `<Type>Params` (`state.LoaderParams`).
- Constructors are `New<Type>` and return `*<Type>`: `NewDiscoveryServer`, `NewControlServer`, `NewDaemon`, `NewStateLoader`.
- Package-level setup that opens a shared resource is `Setup`: `logger.Setup`, `database.SetupDB`.
- Acronyms are words: `DeviceID`, `IPs`, `URL`. New code uses `ID`, not `Id`.
- Unexported helpers are verbs describing the action: `listen`, `serve`, `mapIPsToString`.
- Do not export what is only used inside the package. Interceptors and helpers stay unexported.
- Files: `server.go` for the component, `server_test.go` beside it, `client.go` for a client, specialized helpers in their own file (`identity.go`, `listen.go`).

## Constructors and initialization

- A component constructor takes one config struct and returns `(*Type, error)`. Validate required dependencies and settings there; return a descriptive error instead of panicking.
- Default optional values in the constructor (`nil` logger becomes `slog.Default()`, empty optional setting gets a default). Do not mutate the caller's config.
- Return concrete pointers, not interfaces.
- Build the object graph once in the daemon (`daemon.Run`): create the concrete store, pass it into each component's config. Components do not construct each other and do not reach for globals.
- No DI framework, no service locator, no package-level app singletons. `slog.Default()`, set by `logger.Setup`, is the one exception.

## Dependencies and interfaces

- Interfaces are consumer contracts: declare them in the package that calls the methods, not in the provider and not in a shared "interfaces" package.
  - `discovery.DeviceStore` lists only the methods discovery calls. If `controls` needs the store, it declares its own small interface for the methods it calls.
  - `*database.DeviceDb` satisfies both structurally; the daemon passes the same instance to both.
- Do not import a sibling component package just to reuse its interface. Importing a leaf package such as `database` for the domain type is fine.
- If a domain model ends up shared by many components, extract a dedicated `internal/<domain>` package then, not earlier.

## Lifecycle and context

- Long-running components expose `Run(ctx) error` (plus `Start`/`Stop` when callers need finer control). `Run` blocks until `ctx` is cancelled, then shuts down gracefully.
- `context.Context` is the first parameter of anything doing I/O. Never store a context in a struct.
- Derive request and lifecycle contexts from the passed `ctx`; do not replace it with `context.Background()` inside a component. Use `context.WithoutCancel` only for the bounded shutdown window.
- Compose components with `errgroup.WithContext` in the daemon; one failure cancels the rest.

## Errors

- Return errors. Log-and-continue only for explicitly best-effort work (for example a failed mDNS browse).
- Wrap external failures with context: `fmt.Errorf("failed to X: %w", err)`. Inspect with `errors.Is` / `errors.As`.
- Constructors reject nil required dependencies with a clear message: `"device store is nil"`, `"missing socket path"`.

## Logging

- `log/slog` only. Receive a `*slog.Logger` and store it as `logger`.
- Messages are lowercase, no trailing punctuation, and describe the action: `"starting discovery service"`, `"failed to remove IP address"`.
- Use structured key/value pairs with short, consistent keys: `"error"`, `"port"`, `"instance name"`.
- Debug for successful request handling, Error for failures. Do not log the same error at multiple layers.

## Configuration

- `viper` loads TOML (`meshok.toml`) and `MESHOK_*` environment variables into `config.Config`.
- Internal keys are snake_case (`log_level`); the environment prefix is `MESHOK`. Defaults live in `loadConfig`, conversion and validation in `marshalConfig`.
- Prefer XDG paths (`xdg.StateHome`, `xdg.RuntimeHome`) and accept an explicit path for tests. Current socket default is `/tmp/meshok.sock` until the listener is moved under XDG/systemd.

## Control RPCs

Adding a control command is three mechanical steps:

1. Add the RPC and messages to `proto/control/v1/control.proto`, then regenerate with `buf generate`.
2. Add the method to `controls.ControlServer` in `internal/controls/`.
3. Add the Cobra command in `cmd/` that calls it through the control client.

Keep one `ControlService`; do not split it. The transport (unix socket now; systemd socket activation on Linux and a Windows equivalent later) is chosen inside the control server's listener setup and must not leak into RPC code.

## Platform-specific work

- Keep listener/transport acquisition in a small `listen` function so systemd socket activation can be added as a fallback-first branch, and Windows as a separate implementation, without touching `Run` or the RPCs.
- The daemon must keep working when run manually (`meshok serve`), not only under systemd.

## Tests

- `testify`: `require` for fatal setup, `assert` for value checks.
- Hand-written fakes in the test file (`fakeStore`) instead of mocking frameworks.
- Test names describe behavior: `TestDiscoveryServerAdd`, `TestNewDiscoveryServerValidation`. Use table tests only when the cases are uniform.

## Known deviations

Fix these when the file is touched; do not add new ones:

- `state.LoaderParams` should be `StateLoaderParams`.
- `DeviceId` fields in `state` and `database` should be `DeviceID`.
- `ControlServer.LogginInterceptor` is exported and misspelled; make it unexported `logRequests`.
- `controls` imports `discovery.DeviceStore`; declare a local interface instead.
- `controls.ControlServerConfig` stores its logger as `log`; use `logger` like the rest of the codebase.
