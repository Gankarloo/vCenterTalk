# vCenterTalk

vCenterTalk sends keyboard input to a VM console through the vCenter API.
It is useful when a VM has no network access or no guest agent, but you still need to enter commands through the console.

Public repository: https://github.com/Gankarloo/vCenterTalk

## Current Status

- Go CLI application with tests across config, keyboard mapping, and vSphere integration paths
- Supports sending text to a VM by exact VM name
- Supports four input modes: `-message`, `-file`, piped stdin, and interactive `-i`
- Uses USB HID scan code mapping (US keyboard layout)

## Configuration

Set connection values with flags or environment variables:

- `-url` or `VCENTER_URL`
- `-username` or `VCENTER_USERNAME`
- `-password` or `VCENTER_PASSWORD`
- `-vm` (required)

Flag values take precedence over environment variables.

Example:

```bash
export VCENTER_URL=https://vcenter.example.com
export VCENTER_USERNAME=administrator@vsphere.local
export VCENTER_PASSWORD=your-password

./vTalk -vm "VM Name" -message "hostname\n"
```

## Input Modes

Exactly one input source must be provided:

- `-message "text"`
- `-file path/to/file.txt`
- piped stdin, for example `cat script.sh | ./vTalk -vm "VM Name"`
- interactive mode `-i` (read until Ctrl+D)

If more than one source is provided, the command exits with an error.

### Escape Sequences (`-message` only)

`-message` supports:

- `\n` newline
- `\t` tab
- `\\` backslash

Example:

```bash
./vTalk -vm "VM Name" -message "line1\nline2\tend"
```

## Build

Requirements:

- Go 1.25+
- `just` (optional, for convenience targets)

Build with `just`:

```bash
just linux
just windows
```

Or build directly with Go:

```bash
go build -o vTalk main.go
```

## Test

Run all tests:

```bash
go test ./...
```

## Security Notes

- Do not commit real credentials. Use [.env.example](.env.example) as a template only.
- Local secret files such as `.env` and `.envrc` are gitignored.
- The current client connection uses insecure TLS mode (`insecure=true`) in [main.go](main.go), which skips certificate verification.

## Limitations

- US keyboard layout mapping only
- Unsupported characters return an error
- VM lookup is by exact name
- Console input acceptance depends on VM state and guest readiness