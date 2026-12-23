# cttx

[![Go Report Card](https://goreportcard.com/badge/github.com/faustobranco/cttx)](https://goreportcard.com/report/github.com/faustobranco/cttx)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/faustobranco/cttx)
![Homebrew](https://img.shields.io/badge/homebrew-tap-orange)

**cttx** is a lightweight TUI for switching Kubernetes contexts. It lists the contexts in your `~/.kube/config`, lets you pick one, and exports `KUBECONFIG` in the **current shell only**, so each terminal tab can work against a different cluster.

## Features

- **Interactive Menu**: Fuzzy-search selection powered by `promptui`.
- **Direct Selection**: Use `--connect <context>` to skip the menu.
- **Per-Shell Context**: Every shell has its own `KUBECONFIG`; switching in one tab does not affect the others.
- **Non-Destructive**: `~/.kube/config` is not modified by cttx. The selection is stored in a small file `~/.kube/cttx/<context>.yaml` that only sets `current-context`, and `KUBECONFIG` is set to `<that file>:<your kubeconfig>`.
- **All Contexts Visible**: Tools like `k9s` and `kubectl config get-contexts` still see every context of your kubeconfig.
- **Active Context Marker**: The context in use in the current shell is marked with `*`.
- **Shell Autocomplete**: Zsh completion for context names.

## Installation

### Using Homebrew (Recommended)

```bash
brew tap faustobranco/devopsdb
brew install cttx
```

### Manual Installation

Requires [Go](https://golang.org/doc/install).

```bash
git clone https://github.com/faustobranco/cttx.git
cd cttx
go build -o cttx .
sudo mv cttx /usr/local/bin/
```

Pre-built binaries for Linux and macOS (amd64/arm64) are available on the [Releases](https://github.com/faustobranco/cttx/releases) page.

## Shell Integration (Required)

A program cannot change the environment of the shell that started it. `cttx` prints an `export KUBECONFIG=...` line, and a small shell function applies it. Add this to your `~/.zshrc` (or `~/.bashrc`):

```bash
eval "$(command cttx --init)"
```

Reload the shell and verify:

```bash
source ~/.zshrc
type cttx
# cttx is a shell function
```

Without this step, `cttx` shows a warning and does not change your context.

## Usage

| Command | Description |
|--|--|
| `cttx` | Open interactive menu |
| `cttx --connect <context>` | Select a context directly |
| `cttx --list` | List all contexts (`*` = active in current shell) |
| `cttx --config ./other.yaml` | Use a different source kubeconfig |
| `cttx --init` | Print the shell function |
| `cttx --version` | Show version |

After selecting a context, use `kubectl` as usual:

```bash
cttx --connect microk8s
kubectl config current-context
# microk8s
```

To go back to the default kubeconfig in the current shell:

```bash
unset KUBECONFIG
```

## Shell Completion

If installed via Homebrew, Zsh completion is installed automatically. For manual setup with oh-my-zsh:

```bash
mkdir -p ~/.oh-my-zsh/custom/completions
ln -s "$(pwd)/completion/_cttx.zsh" ~/.oh-my-zsh/custom/completions/_cttx
rm -f ~/.zcompdump*; compinit
```

## Notes

- Files in `~/.kube/cttx/` contain only `current-context` (no credentials).
- Commands that change a context definition (e.g. `kubectl config set-context --current --namespace=...`) write to the file where the context is defined, i.e. your source kubeconfig, affecting all shells.

## License

MIT
