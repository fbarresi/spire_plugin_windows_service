# spire_plugin_windows_service

Agent plugin: WorkloadAttestor `windows_service`

A standalone SPIRE Agent `WorkloadAttestor` plugin that checks whether the
workload process being attested is running as a Windows service and, if
so, resolves the owning service name.

This plugin does not extend or depend on SPIRE's built-in
[`windows`](https://github.com/spiffe/spire/tree/main/pkg/agent/plugin/workloadattestor/windows)
WorkloadAttestor plugin; it is implemented independently and only produces
the `service_name` selector described below. If you also need
user/group/path-based Windows selectors, load the built-in `windows`
plugin alongside this one.

## Configuration

This plugin has no configuration options. It can be added in the following
way in the agent configuration file:

```hcl
WorkloadAttestor "windows_service" {
    plugin_cmd = "path/to/spire_plugin_windows_service.exe"
    plugin_checksum = "sha256-of-the-plugin-binary"
    plugin_data {
    }
}
```

## Workload Selectors

| Selector       | Value                                                                                                                                                                       |
|----------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `service_name` | The name of the Windows service that owns the workload process, only emitted when the attested process is running as a Windows service (e.g. `windows_service:service_name:MyService`) |

If the attested process does not belong to any Windows service, `Attest`
succeeds but returns no selectors.

### How the service name is resolved

The plugin enumerates the services registered with the Windows Service
Control Manager (via `EnumServicesStatusEx`, requesting
`SC_ENUM_PROCESS_INFO` for `SERVICE_WIN32` services in any state) and
matches the workload's process ID (`ProcessId`) against each service's
owning process. If a match is found, that service's name is used as the
value of the `service_name` selector. If more than one service shares the
same host process (as is common for `SERVICE_WIN32_SHARE_PROCESS`
services, e.g. `svchost.exe`), the first matching service name is used.

Failure to enumerate services (e.g. insufficient privileges) is logged as
a warning and does not fail attestation; the plugin simply returns no
selectors in that case.

## Notes

- Enumerating services and reading their process IDs generally requires
  the SPIRE agent's account to hold `SC_MANAGER_ENUMERATE_SERVICE` rights
  on the Service Control Manager, which is normally granted to
  authenticated users by default. If the agent runs under a locked-down
  account without this right, `service_name` selectors will not be
  produced (see [How the service name is resolved](#how-the-service-name-is-resolved)).

## Platform support

This plugin is only supported on Windows. On non-Windows platforms, the
plugin builds but returns `Unimplemented` for `Configure`/`Validate`/`Attest`.

## Example agent configuration

See [`examples/agent.conf`](examples/agent.conf) for a sample SPIRE Agent
configuration file showing how to load and configure this plugin.

## Releases

Pushing a `v*` tag (e.g. `v1.0.0`) triggers the
[Release workflow](.github/workflows/release.yml), which builds the
Windows amd64 plugin binary, computes its SHA256 checksum, and publishes
both as assets on a GitHub Release. Use that checksum as the
`plugin_checksum` value in your agent configuration (see
[examples/agent.conf](examples/agent.conf)).

## Building

```powershell
go build -o spire_plugin_windows_service.exe ./cmd
```

## Testing

```powershell
go test ./...
```
