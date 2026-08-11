# spire_plugin_windows_service

Agent plugin: WorkloadAttestor `windows_service`

A SPIRE Agent `WorkloadAttestor` plugin that **extends** SPIRE's built-in
[`windows`](https://github.com/spiffe/spire/tree/main/pkg/agent/plugin/workloadattestor/windows)
WorkloadAttestor plugin ([documentation](https://github.com/spiffe/spire/blob/main/doc/plugin_agent_workloadattestor_windows.md)).

It embeds the built-in `windows` plugin, so it generates the exact same
Windows-based selectors, using the same mechanism: it opens an access token
associated with the workload process and interrogates the system to
retrieve user and group account information from that token. On top of
that, it additionally checks whether the attested process is running as a
Windows service and, if so, resolves the owning service name via the
Windows Service Control Manager (SCM) and emits a `service_name` selector.

## Configuration

This plugin accepts the same configuration as the built-in `windows`
plugin:

| Configuration                  | Description                                                                                                                                                                                                                                                          | Default |
|---------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------|
| `discover_workload_path`         | If true, the workload path will be discovered by the plugin and used to provide additional selectors                                                                                                                                                                | `false` |
| `workload_size_limit`            | The limit of workload binary sizes when calculating certain selectors (e.g. sha256). If zero, no limit is enforced. If negative, never calculate the hash.                                                                                                          | `0`     |
| `disable_group_name_selectors`   | If true, skips resolving group SIDs to human-readable names, avoiding potentially expensive account name resolution (e.g. against a Domain Controller). Group SID selectors (`group_sid`) are always collected regardless. Only `group_name` selectors are affected. | `false` |

It can be added in the following way in the agent configuration file:

```hcl
WorkloadAttestor "windows_service" {
    plugin_cmd = "path/to/spire_plugin_windows_service.exe"
    plugin_checksum = "sha256-of-the-plugin-binary"
    plugin_data {
    }
}
```

Or, with all options set explicitly:

```hcl
WorkloadAttestor "windows_service" {
    plugin_cmd = "path/to/spire_plugin_windows_service.exe"
    plugin_checksum = "sha256-of-the-plugin-binary"
    plugin_data {
        discover_workload_path = false
        workload_size_limit = 0
        disable_group_name_selectors = false
    }
}
```

## Workload Selectors

All selectors are prefixed with `windows_service:` when used in
registration entries (since that's the name under which this plugin is
registered), e.g. `windows_service:user_sid:...`.

Selectors inherited from the built-in `windows` plugin:

| Selector                                    | Value                                                                                                                                                                                                                   |
|---------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `user_sid`                                  | The security identifier (SID) that identifies the user running the workload (e.g. `windows_service:user_sid:S-1-5-21-759542327-988462579-1707944338-1003`)                                                              |
| `user_name`                                 | The user name of the user running the workload (e.g. `windows_service:user_name:computer-or-domain\myuser`)                                                                                                              |
| `group_sid:se_group_enabled:true`           | The security identifier (SID) that identifies an enabled group associated with the access token from the workload process (e.g. `windows_service:group_sid:se_group_enabled:true:S-1-5-21-759542327-988462579-1707944338-1004`) |
| `group_sid:se_group_enabled:false`          | The security identifier (SID) that identifies a not enabled group associated with the access token from the workload process (e.g. `windows_service:group_sid:se_group_enabled:false:S-1-5-32-544`)                     |
| `group_name:se_group_enabled:true`          | The group name of an enabled group associated with the access token from the workload process (e.g. `windows_service:group_name:se_group_enabled:true:computer-or-domain\mygroup`)                                      |
| `group_name:se_group_enabled:false`         | The group name of a not enabled group associated with the access token from the workload process (e.g. `windows_service:group_name:se_group_enabled:false:computer-or-domain\mygroup`)                                  |

Workload path enabled selectors (available when configured with
`discover_workload_path = true`), inherited from the built-in `windows`
plugin:

| Selector | Value                                                                                                                                   |
|----------|-------------------------------------------------------------------------------------------------------------------------------------------|
| `path`   | The path to the workload binary (e.g. `windows_service:path:C:\Program Files\nginx\nginx.exe`)                                            |
| `sha256` | The SHA256 digest of the workload binary (e.g. `windows_service:sha256:3a6eb0790f39ac87c94f3856b2dd2c5d110e6811602261a9a923d3bb23adc8b7`) |

Selector added by this plugin:

| Selector       | Value                                                                                                                                                                       |
|----------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `service_name` | The name of the Windows service that owns the workload process, only emitted when the attested process is running as a Windows service (e.g. `windows_service:service_name:MyService`) |

If the attested process does not belong to any Windows service, no
`service_name` selector is produced (all other selectors above are still
produced as usual).

### How the service name is resolved

The plugin enumerates the services registered with the Windows Service
Control Manager (via `EnumServicesStatusEx`, requesting
`SC_ENUM_PROCESS_INFO` for `SERVICE_WIN32` services in any state) and
matches the workload's process ID (`ProcessId`) against each service's
owning process. If a match is found, that service's name is used as the
value of the `service_name` selector. If more than one service shares the
same host process (as is common for `SERVICE_WIN32_SHARE_PROCESS`
services, e.g. `svchost.exe`), the first matching service name is used.

Failure to enumerate services (e.g. insufficient privileges) is logged as a
warning and does not fail attestation; the plugin simply omits the
`service_name` selector in that case, and all other selectors are still
returned.

## Security Considerations

The same security considerations documented for the built-in `windows`
plugin apply here, since the base selectors are computed identically:

Malicious workloads could cause the SPIRE agent to do expensive work
calculating a sha256 for large workload binaries, causing a
denial-of-service. Defenses against this are:

- disabling calculation entirely by setting `workload_size_limit` to a
  negative value
- use `workload_size_limit` to enforce a limit on the binary size the
  plugin is willing to hash. However, the same attack could be performed by
  spawning a bunch of processes under the limit.
  The workload API does not yet support rate limiting, but when it does,
  this attack can be mitigated by using rate limiting in conjunction with a
  non-negative `workload_size_limit`.

## Notes

- The workload attestor opens the access token of the calling process
  using [OpenProcessToken](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-openprocesstoken).
  When the workload runs under a more privileged account than the SPIRE
  agent, this requires the agent process to have the
  [SE_DEBUG_NAME](https://learn.microsoft.com/en-us/windows/win32/secauthz/privilege-constants)
  privilege. The SPIRE agent attempts to enable this privilege at startup
  and logs a warning if it cannot. Ensure the account running the SPIRE
  agent has been granted this privilege if attestation of higher-privileged
  workloads is needed.

- An enabled group in a token is a group that has the
  [SE_GROUP_ENABLED](https://docs.microsoft.com/en-us/windows/win32/secauthz/sid-attributes-in-an-access-token)
  attribute.

- User and group account names are expressed using the
  [down-level logon name format](https://docs.microsoft.com/en-us/windows/win32/secauthn/user-name-formats#down-level-logon-name).

- Enabling `disable_group_name_selectors` will cause existing workload
  registration entries that use `group_name` selectors to stop matching.
  Operators should audit those entries and switch them to `group_sid`
  selectors before enabling this flag.

- Enumerating services and reading their process IDs generally requires
  the SPIRE agent's account to hold `SC_MANAGER_ENUMERATE_SERVICE` rights
  on the Service Control Manager, which is normally granted to
  authenticated users by default. If the agent runs under a locked-down
  account without this right, `service_name` selectors will not be
  produced (see [How the service name is resolved](#how-the-service-name-is-resolved)).

## Platform support

This plugin is only supported on Windows. On non-Windows platforms, the
plugin builds but returns `Unimplemented` for `Configure`/`Attest`, matching
the behavior of the built-in `windows` plugin.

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

