# airdropsionodes: airdrops.io nodes console (concept, v1.3)

An interactive console for installing and managing testnet and airdrop nodes on a server. Same idea as cpinodes from CPITM: node scripts live in a GitHub repo, the console loads them, checks them and runs them. On top of that it adds signed scripts, a review step before anything changes the server, and a proper line editor.

## Try it in one minute

```bash
git clone https://github.com/Joyman5/adionodes && cd airdropsionodes
# download airdropsionodes-linux-amd64.tar.gz from Releases into this folder
tar -xzf airdropsionodes-linux-amd64.tar.gz && bash demo.sh
```

Safe things to type: `nodes`, `flop`, `info`, `view install`, `back`, `system ports`, `hardware`, `help`. Tab completes commands and node names, arrows walk the history.

```
adio >>> nodes                # nodes, requirements, does this server fit
adio >>> flop                 # open a node
adio › flop >>> view install  # read the script before running it
adio › flop >>> install       # asks: [y]es / [v]iew script / [N]o
adio › flop >>> status        # services, wallet, balance, last sessions
adio › flop >>> vouchers      # agent vouchers and sessions per day
adio › flop >>> logs          # Ctrl+C stops the logs, the console stays open
adio › flop >>> back
adio >>> other docker-install
```

One-shot from bash: `./airdropsionodes install flop`, `./airdropsionodes status flop`.

## Folder

| Path | What it is |
|---|---|
| `Flop/` | FLOP Labs testnet agent: Install, Delete, Update, Logs, Status and `info.json` |
| `Other/` | Utility scripts: Docker, Rust, UFW, server status |
| `system-commands.json` | Diagnostic one-liners for the `system` command |
| `console/` | Go source of the console (standard library only) and `build.sh` |
| `demo.sh` | Runs the console against this repo locally |

The console reads node folders straight from the root of this repo; `console/` has no `info.json`, so it is not treated as a node.

## Security model

The console runs scripts with sudo, so whoever can change the scripts controls every server. Everything below is about making that hard.

1. **Signed scripts.** The team signs the repo with an offline ed25519 key. The public key is built into the console. The console refuses to load a repo whose `manifest.sig` does not match, and refuses any script whose SHA-256 differs from `manifest.json` or is missing from it. A stolen GitHub account is no longer enough to push code to servers.
2. **Pinned commit.** On start the branch or tag is resolved to one commit, and every file of the session comes from that commit. Set `AIRDROPSIONODES_REF=v1.2.0` to pin a release.
3. **Review before change.** `install` and `update` ask `[y]es / [v]iew script / [N]o`, default No. `delete` needs the node name typed. `view <node> <action>` shows the exact script that will run, with its hash.
4. **Script checks.** 1 MB limit, `#!` shebang required, CRLF fixed, and `rm -rf /`, `mkfs`, `dd` to a disk, fork bombs and `chmod -R 777 /` are refused. This list catches mistakes, not attackers; the signature is the real protection.
5. **One change at a time.** A lock stops two installs or updates running in parallel on one server.
6. **Requirements check.** `install` warns when the server is below the node's CPU, RAM or free disk.
7. **Audit log.** Every command, script path and result goes to `~/.airdropsionodes/logs/` (mode 600). History is in `~/.airdropsionodes/history`.
8. **Tokens.** Only read from the environment, never written to disk. A public scripts repo needs no token at all.

What stays on the operator: the scripts themselves install software with `curl | sh` from Docker, rustup and NodeSource, and the FLOP keystore and its password end up on the server in root-only files.

## Release flow

```bash
# once: create the team key, keep airdropsionodes-signing.key offline (password manager / hardware)
./airdropsionodes keygen
# -> prints the public key

# every change to the scripts
./airdropsionodes sign . airdropsionodes-signing.key
./airdropsionodes verify .
git add . && git commit -m "Update Flop" && git tag v1.2.0 && git push --tags

# build the console with the repo and public key baked in
cd console && ./build.sh Joyman5/adionodes main <PUBLIC_KEY>
# pack dist/airdropsionodes-linux-amd64 as airdropsionodes-linux-amd64.tar.gz, attach it and dist/SHA256SUMS to a GitHub release
```

On a server:

```bash
wget https://github.com/Joyman5/adionodes/releases/latest/download/airdropsionodes-linux-amd64.tar.gz
tar -xzf airdropsionodes-linux-amd64.tar.gz && ./airdropsionodes
```

## Adding a node

1. Folder `NewNode/` with `info.json`:
   ```json
   {
     "name": "NewNode",
     "description": "One line about the node",
     "cpu": "4 CPU",
     "ram": "8 GB RAM",
     "disk": "200 GB SSD",
     "os": "Ubuntu 22.04",
     "containers": ["newnode"],
     "guide": "https://airdrops.io/newnode/"
   }
   ```
2. Scripts `Install-NewNode.sh` and `Delete-NewNode.sh`, optional `Update-`, `Logs-`, `Status-NewNode.sh`. Any other `<Action>-NewNode.sh` becomes an extra command, like `Vouchers-Flop.sh` gives `vouchers flop`.
3. `sign`, commit, push. The console picks it up on start or after `refresh`, no rebuild.

`containers` feeds the `my` command. Utility scripts go into `Other/` plus `Other/info.json`, diagnostics into `system-commands.json`.

## Settings

| Variable | What it does |
|---|---|
| `AIRDROPSIONODES_REPO` | Scripts repo `owner/repo`, overrides the built-in one |
| `AIRDROPSIONODES_REF` | Branch, tag or commit, `main` by default |
| `AIRDROPSIONODES_GITHUB_TOKEN` | Token for a private repo (`GITHUB_TOKEN` also works) |
| `AIRDROPSIONODES_LOCAL_PATH` | Load scripts from a local folder |
| `AIRDROPSIONODES_TRUSTED_KEY` | Public key for testing signing without a rebuild (ignored when a key is built in) |
| `NO_COLOR` | No colours |

The banner is the site name set in a standard figlet font, not the official logo.
