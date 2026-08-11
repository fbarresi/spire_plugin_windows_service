# spire_plugin_windows_service

A SPIRE Agent `WorkloadAttestor` plugin named **`windows_service`** that
extends SPIRE's built-in [`windows`](https://github.com/spiffe/spire/tree/main/pkg/agent/plugin/workloadattestor/windows)
WorkloadAttestor plugin.

It embeds the built-in `windows` plugin, so it accepts the exact same
configuration and produces the exact same base selectors
(`user_name`, `user_sid`, `group_name`, `group_sid`, `path`, `sha256`).
In addition, it checks whether the attested process belongs to a Windows
service (via the Service Control Manager) and, if so, resolves the owning
service name and adds a `service_name` selector.

## Selectors

In addition to all selectors produced by the built-in `windows` plugin,
this plugin adds:

| Selector       | Description                                             |
|----------------|----------------------------------------------------------|
| `service_name` | The name of the Windows service that owns the process, if the attested process is running as a Windows service. Not emitted if the process does not belong to a service. |

Example selector: `windows_service:service_name:MyService`

## Configuration

Same options as the built-in `windows` plugin:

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

| Configuration                  | Description                                                                                 | Default |
|---------------------------------|-----------------------------------------------------------------------------------------------|---------|
| `discover_workload_path`         | Discover the path to the workload binary on disk (and use it for `path`/`sha256` selectors). | `false` |
| `workload_size_limit`            | Max size (bytes) of the workload binary to hash for the `sha256` selector (`0` = no limit, `-1` disables hashing). | `0`     |
| `disable_group_name_selectors`   | Disable resolution and emission of `group_name` selectors (only `group_sid` will be produced). | `false` |

## Building

```powershell
go build -o spire_plugin_windows_service.exe ./cmd
```

## Testing

```powershell
go test ./...
```

