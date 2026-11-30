# Provision Status

Grendel has a very simple provision status tracker built in. Only the latest status is kept so a new network boot starts it over.

```
grendel node status cpn-a01-[01-40]
```

The web UI shows the same thing in the **Status** column of the nodes table and in the provision tab on the node page, along with any failed units.

## States

| State | Set when |
|---|---|
| `pxe` | the node asks Grendel's DHCP for a network boot |
| `ipxe` | the node fetches its iPXE script |
| `config` | the booted OS fetches its ignition, kickstart, or cloud-init config |
| `booting` | `grendel-beacon` reports that systemd is still starting units |
| `failed` | `grendel-beacon` reports failed units, or a script reports a failure |
| `completed` | `grendel-beacon` reports a clean boot, or something POSTs the `complete` endpoint |

The `booting`, `failed`, and automatic `completed` states require running the `grendel-beacon` binary on the nodes.

Without the beacon, a node stays at `config` until something POSTs `{{ $.endpoints.CompleteURL }}`. To only mark the status as completed and leave the provision flag alone, add `?unprovision=false`:

```
curl -X POST "{{ $.endpoints.CompleteURL }}?unprovision=false"
```

## Beacon

`grendel-beacon` is a small static Linux binary that talks to systemd directly over `/run/systemd/private` and reports additional boot information back to Grendel.

```
grendel-beacon watch [--complete] [--interval 10s] [--timeout 45m]
```

`watch` follows systemd until the boot finishes. It reports `booting` while units are starting,
then the result:
- `completed` when the system reaches `running`
- `failed` with the list of failed units when it ends up `degraded`
- `failed` when the boot hasn't finished by `--timeout`

Grendel only takes a report while the node's boot token is valid (`provision.token_ttl`). `--timeout` counts from when `watch` starts, so set it to be shorter than the token ttl.

With `--complete`, a clean boot also turns provisioning off for the node, just as the `complete` endpoint does.


`report` sends a single report, for scripts such as a kickstart `%post`.

```
grendel-beacon report --state failed --message "raid setup failed"
grendel-beacon report --state completed --complete
```


Both commands read the node's status URL from `--url` or `GRENDEL_STATUS_URL`. In a provision
template that URL is `{{ $.endpoints.StatusURL }}`. Use `--insecure` (or `GRENDEL_INSECURE=true`)
when the provision server has a self-signed certificate.

### Facts

Each report can carry **facts**: named values describing the node, shown on its Provision tab. `watch` sends them with its first progress report, so a stuck boot still shows what it is running, and again with its final report.

Built in:

| Facts | From |
|---|---|
| `os.*` | lowercased keys in `/etc/os-release` |
| `kernel.release` | `uname -r` |

**Site facts** are given with `--fact key=value`, which can be repeated, on either command:

```
grendel-beacon watch --fact site.rack_pdu=pdu-a01-1 --fact slurm.version=24.05
grendel-beacon report --state booting --fact site.raid_layout=raid10
```

`watch` always sends the built in facts while `report` sends only the facts given with `--fact`.

**Limits:**
- **Keys:** lowercase letters, digits, `.`, `_` and `-`, up to 64 characters. The beacon refuses a `--fact` with any other key.
- **Values:** up to 1 KB.
- **Count:** a node keeps at most 64 facts.

### Served by Grendel

The deb and rpm packages install `grendel-beacon-amd64` and `grendel-beacon-arm64` in
`/usr/lib/grendel/beacon`. Otherwise download them from the release and put them in a
directory on the Grendel server. See the following config options:

```sh
grendel config describe --section provision.beacon
```

Grendel serves the binaries at `/beacon/<arch>`. The default butane template then adds three things to the ignition config:
- a download of the binary for the node's arch to `path`
- `/etc/grendel/beacon.env` with the status URL
- an enabled `grendel-beacon.service` that runs `watch`

`complete = true` adds `--complete` to that service.

### Custom

For a custom template, or a provisioning method other than ignition, the unit needs the status
URL:

```ini
# /etc/systemd/system/grendel-beacon.service
[Unit]
Description=Report provision status to grendel
Wants=network-online.target
After=network-online.target

[Service]
Type=simple
Environment=GRENDEL_STATUS_URL={{ $.endpoints.StatusURL }}
ExecStart=/usr/bin/grendel-beacon watch{{ with $.beacon.timeout }} --timeout {{ . }}{{ end }}

[Install]
WantedBy=multi-user.target
```

In a kickstart, the unit can be written and enabled in `%post`, so that it reports how the installed OS comes up on its first boot.
