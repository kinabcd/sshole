# sshole

English | [繁體中文](README-zh.md)

A small, self-contained SSH server written in Go, built mainly for getting a
shell on Windows machines. Copy one binary over, run it, and connect with
any standard SSH client.

- Single static binary, no dependencies on the target machine
- Interactive shell with a real PTY (`cmd.exe` on Windows, `bash`/`sh` on Linux)
- One-shot command execution (`ssh host <command>`) with exit status
- SFTP subsystem, so `scp`/`sftp`/`sshfs` work
- Public-key and password authentication
- Installs itself as a Windows service

## Install

Download `sshole-windows-amd64.exe` or `sshole-linux-amd64` from the
[latest release](https://github.com/kinabcd/sshole/releases/latest). A new
release, versioned `yyyymmdd.N`, is built automatically on every push to
`main`.

Or build it with Go 1.27 or later:

```sh
go install github.com/kinabcd/sshole/cmd/sshole@latest
```

Or from a checkout:

```sh
go tool make          # builds out/sshole.exe (Windows, default)
go tool make linux    # builds out/sshole (Linux)
go tool make clean    # removes out/
```

## Quick start

Set a login password (or add public keys to `authorized_keys`), then start
the server. sshole refuses to start until at least one of them is configured.

```console
> sshole.exe password
New password:
Retype new password:
> sshole.exe
sshole: config directory: C:\Users\you\sshole
sshole: password login enabled
sshole: 0 authorized public key(s) loaded
sshole: listening addr=[::]:22007
```

Then connect from another machine:

```sh
ssh -p 22007 anyuser@<host>
```

The username is ignored; you get a session running as whatever account
`sshole` itself runs as.

## Running as a Windows service

From an elevated (Administrator) prompt:

```console
> sshole.exe svc install
> sshole.exe svc start
```

The service is set to start automatically on boot. To remove it:

```console
> sshole.exe svc stop
> sshole.exe svc uninstall
```

`svc install` registers the binary at its current path, so put it somewhere
permanent first. The config directory (`-dir`, `SSHOLE_CONFIG_DIR`, or the
current directory) is resolved to an absolute path and saved into the service's
command line, along with any `-listen` flag, e.g.
`sshole.exe -dir D:\sshole -listen :2222 svc install`.

A service runs as `LocalSystem` by default, which means **SSH sessions get
SYSTEM privileges**. Set a password with `sshole.exe password` or add
public keys before starting the service, or it will exit immediately.

On Linux, `svc` subcommands are not supported; use systemd or your own
service manager to run `sshole`.

## Configuration

All state lives in one directory, which defaults to the current working
directory. To use a different directory, pass `-dir <path>` or set
`SSHOLE_CONFIG_DIR`. `-dir` takes precedence over the environment variable.

| File               | Purpose                                                    |
|--------------------|------------------------------------------------------------|
| `config.json`      | Listen address, bcrypt password hash, session directory    |
| `host_ed25519_key` | Server host key, generated on first run                    |
| `authorized_keys`  | Client public keys allowed to log in, OpenSSH format       |

`config.json` looks like this:

```json
{
  "listen": ":22007",
  "passwordHash": "$2a$10$...",
  "workDir": "~/projects"
}
```

- **Change the port:** edit `listen`, or pass `--listen host:port` on the
  command line to override it for one run.
- **Use keys only:** add your public keys to `authorized_keys`, then run
  `sshole password -d` to delete the password and turn off password login.
- **Set or change the password:** run `sshole password` and type the new
  password at the prompt (add `-dir <path>` if you use a custom directory).
  Other settings are kept. You can also pass it as an argument
  (`sshole password <new-password>`), but then it ends up in your shell
  history, or pipe it in on stdin.

- **Change the starting directory:** shells, commands and SFTP sessions start
  in the home directory of the user running `sshole` (for the Windows service,
  that is the `LocalSystem` profile). Set `workDir` to start somewhere else:
  an absolute path, a path starting with `~/` for one under the home
  directory, or a relative path, which is relative to the config directory.
  The directory must exist, or `sshole` refuses to start.

Restart `sshole` after changing any of these files.

## Usage examples

```sh
# Interactive shell
ssh -p 22007 user@host

# One-shot commands (run through cmd.exe /C on Windows)
ssh -p 22007 user@host dir C:\\
ssh -p 22007 user@host powershell -Command "Get-Process"

# File transfer
scp -P 22007 build.zip user@host:C:/temp/
sftp -P 22007 user@host
```

## Limitations

- Port forwarding, agent forwarding and X11 forwarding are not supported.
- `env` requests from the client are ignored.
- SFTP has full filesystem access, with no chroot.
- All authenticated users run as the same OS account.

## Security

`sshole` gives anyone with valid credentials a shell with the server's
privileges. Run it only on networks you trust, prefer public-key
authentication, and keep the config directory readable only by
administrators.

## License

[MIT](LICENSE)
