# Windows 11 Development Setup

Primary setup: DeepSeek Harness Desktop on Windows 11, repository on the Windows filesystem, `make` targets run through Git Bash.

## Prerequisites

| Tool | Install (PowerShell) | Why |
|------|----------------------|-----|
| Git for Windows (includes Git Bash) | `winget install Git.Git` | `bash` for `make` targets and scripts |
| GNU Make | `winget install ezwinports.make` `[VERIFY: package id]` | `make` targets |
| jq | `winget install jqlang.jq` | Agent setup scripts |
| Node.js 22 LTS or later | `winget install OpenJS.NodeJS.LTS` | `npx` for DSH CLI and spec linters |
| Go | `winget install GoLang.Go` | Services |
| Python 3.12 | `winget install Python.Python.3.12` | Phase 2 workers |
| Docker Desktop (WSL 2 backend) | `winget install Docker.DockerDesktop` | `make dev-up`, testcontainers |

`make bootstrap` builds Go tools with `go install`. `sqlc` needs a C compiler (CGO): install one (for example `winget install BrechtSanders.WinLibs.POSIX.UCRT`) or run `make bootstrap BOOTSTRAP_SKIP=sqlc` until a service needs it.

After installing, make sure `C:\Program Files\Git\bin` is on `PATH` before `C:\Windows\System32`, so `bash` resolves to Git Bash and not to the WSL launcher. Check with `where bash` in PowerShell; the first line must be the Git path.

## Clone

```powershell
git config --global core.autocrlf false
git clone https://github.com/balxor/snupe.git C:\src\snupe
```

`.gitattributes` forces LF line endings; `core.autocrlf false` avoids CRLF conversion that breaks bash scripts. Use a short path such as `C:\src\snupe` to stay below Windows path length limits in `node_modules`.

## DSH home and profile

DeepSeek Harness resolves its home in this order: configured path, `DSH_HOME`, then `~/.dsh`. On Windows `~` is `%USERPROFILE%`, so the default is `C:\Users\<you>\.dsh`. The scripts use the same order (see `scripts/lib/dsh-env.sh`) and print which value they used.

To use another location, set it in `.dsh/.env`:

```
DSH_HOME=D:/tools/dsh
```

Forward slashes or backslashes both work; the scripts convert the path for Git Bash.

### Which profile

DSH Desktop owns the profile `desktop` exclusively while it runs; the DSH CLI cannot change that profile. The team's DSH Desktop on Windows 11 can open other profiles (confirmed 2026-11-30), so the standard setup is the first row. The second row is a fallback for builds that cannot.

| Desktop can open profile `snupe` | Setup |
|----------------------------------|-------|
| Yes (standard) | Keep `DSH_PROFILE` empty. `make agent-setup` installs plugins into `snupe` through the CLI. Open profile `snupe` in Desktop. |
| No | Set `DSH_PROFILE=desktop` in `.dsh/.env`. `make agent-setup` prints the plugin list and versions; install them from the Desktop plugin marketplace. `make agent-check` then verifies the installed versions. |

## Run

From Git Bash or PowerShell in the repository root:

```
make agent-setup
make agent-check
```

## Agent shell

DSH ships Bash and PowerShell tools. `AGENTS.md` commands assume `make` and `bash` are on `PATH`. If an agent session runs commands in PowerShell, `make <target>` still works because `make` invokes `bash` for recipes.

## Known issues

| Symptom | Cause | Fix |
|---------|-------|-----|
| `/usr/bin/env: 'bash\r': No such file or directory` | CRLF line endings | `git rm --cached -r . && git reset --hard` after setting `core.autocrlf false` |
| `make: bash: No such file or directory` | Git Bash not on `PATH` | Add `C:\Program Files\Git\bin` to `PATH` |
| `bash` opens WSL instead of Git Bash | WSL launcher earlier on `PATH` | Reorder `PATH`, check with `where bash` |
| Plugins installed but not visible in Desktop | Script wrote to another `DSH_HOME` or profile | Compare the `using DSH_HOME=...` line from `make agent-check` with the Desktop data location |
