# wakelab

**Wake and sleep your whole homelab from the CLI.**

`wakelab` provides the `wake` command: Wake-on-LAN plus SSH control for a group
of home servers. Native magic packets (no `wakeonlan` dependency), ssh-config-style
host files, groups, relay wakes for machines on another subnet, readiness waits,
scheduled wakes via cron, LAN scanning, and a config doctor — in one static binary
for Linux and macOS.

## Install

Homebrew (Linux or macOS):

```
brew install DiegoHeer/tap/wakelab
```

Go:

```
go install github.com/DiegoHeer/wakelab/cmd/wake@latest
```

Or grab a binary from the [releases page](https://github.com/DiegoHeer/wakelab/releases).

## Usage

### How hosts are found

`wake` reads your `~/.ssh/config`. Every concrete `Host` there is a target, with
no setup (`Include` files too; wildcards and `Match` blocks are skipped).

`~/.wol_hosts` only adds what SSH config cannot hold: the wake data. It uses the
same block style:

```
Host desktop
    Mac        b0:41:6f:16:32:ee
    Broadcast  255.255.255.255
    Via        proxmox          # send the wake from this SSH host (optional)

Host github.com
    Ignore     yes              # never list or wake this one
```

- **The MAC is learned for you.** `wake status` reads the MAC of any online host
  that has none and saves it. Or set it yourself: `wake edit nas --mac <MAC>`.
- **Hide hosts you never wake** (git servers, cloud VMs): `wake ignore github.com`.
- **Machines without SSH** (a PC you only wake): `wake add pc --mac <MAC>` or
  `--ip <IP>`. They show as `wake-only` in `wake ls`.
- Groups live in `~/.wol_groups`.

Change your SSH config, and `wake` follows it on the next run.

### Commands

```
wake desktop                  # wake one host
wake minirack --wait          # wake a group, poll until every host is up
wake all                      # wake every host that has a MAC
wake status                   # online/offline table (learns missing MACs)
wake status desktop           # one line; exit 1 when offline
wake status desktop --json    # machine-readable status
wake ls                       # quick host list
wake edit nas --mac aa:bb:cc:dd:ee:ff
wake edit nas --via proxmox
wake ignore github.com        # hide it; 'wake ignore --undo github.com' shows it again
wake add pc --ip 192.168.1.50 # a wake-only machine (not in ~/.ssh/config)
wake group add minirack --devices cluster1 cluster2 cluster3
wake poweroff desktop         # over SSH (asks first; -y skips)
wake suspend desktop          # sleep it — wake it again with 'wake desktop'
wake schedule add server 07:00
wake scan                     # discover devices on your LAN
wake doctor                   # check the config for problems
```

Every command has `--help`.

### Tab completion

Run once, then open a new shell:

```
wake completion install
```

It detects your shell from `$SHELL` (or pass `bash`, `zsh`, or `fish`) and
writes the completion script where your shell picks it up automatically.
Raw scripts are also available via `wake completion bash|zsh|fish`.

## Build from source

```
git clone https://github.com/DiegoHeer/wakelab
cd wakelab
make build
./bin/wake --help
```

## License

GPLv3 — see [LICENSE](LICENSE).
