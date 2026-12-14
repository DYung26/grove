# 🌳 Grove

> *A grove is a small group of trees growing closely together, typically without dense underbrush.*

`git worktree` lets you grow more than one tree from the same repo — a branch checked out here, another checked out there, all sharing one root. Grove is what keeps that grove tidy: it makes sure every new tree gets what it needs to grow *fast*, without each one dragging in its own tangled undergrowth of `node_modules`.

## The problem

Worktrees are one of git's best features and one of its most annoying to actually live with. Every new worktree starts bare — no `node_modules`, no `target`, no `.venv` — so before you can do anything you're sitting through a full dependency install, again, for a branch you might use for twenty minutes. Multiply that by however many worktrees you keep around, and the "just check out a quick branch to review this PR" workflow stops being quick.

The obvious fix — copy the dependency dirs over — trades install time for disk space and copy time instead, which barely feels like a fix at all once `node_modules` is a few gigabytes.

## The moat

Grove clones dependency directories into every new worktree using **copy-on-write reflinks** (`FICLONE`) instead of a real copy. The new worktree's `node_modules` looks and behaves like a completely independent directory, but until something inside it actually changes, it shares the same disk blocks as the original. You get a full, isolated dependency tree in the time it takes to clone a file's metadata — not its contents.

That's the part other worktree tooling doesn't do. Most tools stop at `git worktree add` with a nicer interface. Grove treats "does this new worktree actually have working dependencies yet" as the real problem, and solves it three layers deep:

- **Native CoW where the filesystem already supports it** (Btrfs, XFS with reflink, APFS) — no setup, it just works.
- **A self-provisioned Btrfs loopback pool as a fallback** on filesystems that don't support reflink natively (ext4, most of Linux by default). Grove sets this up itself — installs `btrfs-progs`, creates the image, mounts it, wires up `fstab` — so you get CoW behavior even on a filesystem that was never built for it. Reflink can never cross filesystems, though, so `grove pool init` also moves the *current repo's own* dependency dirs into the pool (symlinked back into place) the first time it runs — without that, cloning from an ext4 main repo into a Btrfs-backed worktree could still never actually reflink, pool or no pool.
- **Honest degradation when neither is available** — hardlink or full-copy, chosen by you, never silently.

Everything downstream of that — tracking worktrees, migrating pre-existing ones, catching drift, and reporting the actual space saved — exists to make the CoW cloning actually reliable to live with day to day, not just a neat trick for the happy path.

## Install

```bash
git clone https://github.com/dyung/grove.git
cd grove
go build -o grove .
mv grove /usr/local/bin/   # or anywhere on your $PATH
```

Requires Go 1.22+. On Linux, `grove pool init` will offer to install `btrfs-progs` and `rsync` for you the first time it needs them — no manual setup required.

## Quick start

```bash
cd my-project
grove create feature-x        # new worktree, deps cloned via CoW
grove open feature-x          # drop into a subshell inside it
grove list                    # see every worktree Grove is tracking
grove install-completions     # install shell completion for your shell
grove remove feature-x        # done with it — clean it up
```

## Commands

| Command | What it does |
|---|---|
| `grove create <branch>` | Creates a new worktree for `branch` (making the branch too, if it doesn't exist yet) and clones its dependency dirs in via reflink, falling back gracefully if the destination can't support it. |
| `grove list` | Lists every worktree Grove is currently tracking. |
| `grove completion <shell>` | Prints a shell completion script for `bash`, `zsh`, `fish`, or `powershell`; you can source or install the output yourself. |
| `grove install-completions [shell]` | Installs a completion script in the current user's shell completion directory. Auto-detects from `$SHELL` if omitted. Use `--shell` to specify the shell, or `--force` to replace an existing Grove completion file. |
| `grove open <name-or-branch>` | Drops you into a subshell rooted at the worktree, matched against Grove's tracked name first and falling back to any git branch (works for the main repo too). `--print` prints the bare path instead, for `cd $(grove open <name-or-branch> --print)`. |
| `grove rename <old-name> <new-name>` | Renames a tracked worktree: moves its directory via `git worktree move` and updates the registry to match, so its branch and git state stay correctly linked at the new path. |
| `grove remove <name>` (alias `rm`) | Removes one named worktree and stops tracking it. After removal, Grove asks whether to delete its local branch; merged branches are deleted safely, while unmerged branches require a separate explicit force-delete confirmation. `--force` skips worktree-removal confirmations and allows removal despite uncommitted changes. |
| `grove clean [name]` | Without a name, reviews tracked worktrees, showing filesystem health, staged/unstaged/untracked changes, and commits ahead/behind an upstream, then lets you select one to remove. `grove clean <name>` removes one directly. Grove then asks whether to delete its local branch. `--force` skips worktree-removal confirmations and allows removal despite uncommitted changes; it does not automatically force-delete a branch. |
| `grove prune` | Reconciles stale Grove registry entries with Git when the worktree directory has already disappeared, removing the registry entry and any stale Git worktree metadata. It never deletes a worktree directory; use `grove clean` to review extant or orphaned worktrees. `--dry-run` previews the entries that would be reconciled without changing anything. This is not the command for choosing worktrees you no longer want; use `grove clean` for that. |
| `grove adopt <path>` | Starts tracking a worktree that already exists but that Grove didn't create — an old manual checkout, or one from before you started using Grove. Registry-only; doesn't touch dependency dirs. |
| `grove repair <name>` (alias `sync-deps`) | Retrofits CoW onto an already-tracked worktree: migrates the worktree's own directory into the pool first if it's still on a plain, non-reflinkable filesystem (the case for anything created before the pool existed, or adopted from a pre-Grove layout), then retrofits its dependency dirs the same way `adopt` leaves them or a fallback previously did. |
| `grove share [name]` | Links local-only files from the main repo into one tracked worktree or all tracked worktrees. Existing copies are kept by default; linking over one requires confirmation and preserves the old copy as `.grove-bak`. |
| `grove status` (alias `doctor`) | Reports drift: tracked worktrees whose deps aren't fully reflinked (repair candidates), and git worktrees on disk that Grove isn't tracking at all (adopt candidates). Doesn't fix anything itself — just tells you what needs attention. |
| `grove savings` (alias `du`) | Shows how much disk space CoW is actually saving: each tracked worktree's dependency-dir size on disk vs. what it would be without CoW, which clone mode (reflink/hardlink/copy/n/a) it's using, and a total across every worktree. |
| `grove pool init` | Sets up the Btrfs loopback pool on filesystems without native reflink support, and moves the current repo's own dependency dirs into it (symlinked back into place) so they become a valid reflink source. When run inside a repo whose worktree filesystem already supports reflinks (such as Btrfs), it reports that the pool is unnecessary and skips setup/migration. `--size` sets the size in GiB. |
| `grove pool status` | Shows whether the pool is currently mounted. |

### Shell completions

Run `grove install-completions` to install completions for the shell named by `$SHELL` (Bash is the fallback on Unix; PowerShell is the fallback on Windows). Or choose one explicitly with `grove install-completions zsh`, `grove install-completions fish`, and so on. Existing completion files are not overwritten unless `--force` is passed. `grove completion <shell>` remains available to print the generated script without installing it.

The generated completion supports Grove commands, subcommands, flags and the following dynamic values: local Git branches for `grove create`; tracked Grove worktree names for `grove remove`, `grove clean`, `grove repair`, `grove share` and the first argument of `grove rename`; and both tracked names and local branch names for `grove open`. Completion values are discovered at tab-completion time from the current repository, not cached in the script. Remote-only branches are not included unless they also exist as local branches. File installation and shell activation are distinct: Grove reports any shell-specific setup still required (for example, enabling Zsh `compinit` or sourcing the PowerShell script in your profile).

Both `grove create` and `grove repair` also take:

- `--from <worktree-or-path>` — clone dependency dirs from a different worktree instead of the main repo. Useful when a sibling worktree already has richer state than the main repo does, or one that was adopted with a plain (non-reflinked) copy of its own. If that worktree isn't already pool-resident, Grove migrates its dependency dirs into the pool first (same as `grove pool init` does for the main repo) so the clone can actually reflink instead of silently falling back to hardlink/copy.
- `grove create` additionally takes `--no-deps` to skip dependency cloning entirely.

## Storage protection

Every Grove command checks the free capacity of the pool and the filesystem backing `~/.grove/pool.img`, including available bytes and inodes. Commands warn at 85% usage. At 90%, storage-intensive operations such as creating or repairing worktrees and migrating/resizing the pool are blocked. At 95%, all ordinary mutations are blocked. The effective usage is the higher of block and inode utilization, so inode exhaustion is handled before file creation starts failing.

The thresholds can be overridden with `GROVE_STORAGE_WARN_PERCENT`, `GROVE_STORAGE_BLOCK_PERCENT`, and `GROVE_STORAGE_CRITICAL_PERCENT`. Values must be integers from 1 to 100 and satisfy `WARN < BLOCK < CRITICAL`. Defaults are 85, 90, and 95 respectively.

Mutating commands are serialized with an OS file lock so concurrent Grove processes cannot independently pass the same capacity check. Capacity is checked again before long-running worktree migrations, dependency repairs, and pool resize operations. A read-only pool blocks operations that would write to it; `grove pool repair` remains available to recover it. Read-only diagnostics and emergency cleanup/recovery commands remain available when capacity thresholds are reached. ENOSPC and EROFS failures are reported with recovery guidance; use `grove pool status`, `grove clean`, `grove cleanup`, or `grove pool repair` as appropriate.

## Configuring dependency dirs

Grove already knows the common cases — `node_modules` for npm, `target` for Cargo, `.venv` for Python, nothing extra for pnpm (its `node_modules` is mostly symlinks into a shared store already, so cloning it wins nothing). For anything else, drop a `.grove.json` in the repo root:

```json
{
  "dependency_dirs": ["vendor"],
  "exclude_dependency_dirs": ["target"],
  "shared_paths": ["config/local.json"],
  "exclude_shared_paths": [".env.test"]
}
```

`dependency_dirs` adds to the built-in set for your project type; `exclude_dependency_dirs` removes entries even if Grove would normally include them. `shared_paths` adds paths to the local-only files Grove links from the main repo into new worktrees; `exclude_shared_paths` removes paths from the defaults and configured list. By default, Grove shares untracked `.env`, `.env.*`, and `.envrc` files throughout the repo (excluding common example/template files and generated/dependency directories), plus `docs/_local/`. These paths are symlinks, not reflinks, so edits are visible from every worktree. Run `grove share` to reconcile existing worktrees. Commit this file — it describes the project, not your local machine.

For cross-repo defaults (for example, sharing `AGENTS.md`, `CLAUDE.md`, or `.agents` across every repository without repeating `.grove.json`), create a global config at `~/.grove/config.json` (or `$XDG_CONFIG_HOME/grove/config.json`, or point `GROVE_CONFIG` to a custom file) using the same JSON schema. Per-repo `.grove.json` extends global additions, can exclude global additions via `exclude_*`, and can re-include globally excluded entries via `dependency_dirs` / `shared_paths`.

## Why "Grove"

A `git worktree` is, in git's own words, a tree — a working copy of a repo checked out to some path. A repo that grows several of them isn't a forest; it's smaller and more deliberate than that, all rooted in the same place. That's a grove. And the actual definition Grove is named after is doing double duty on purpose: *"typically without dense underbrush"* is the whole pitch. Every other worktree tool lets the grove grow; this one keeps the underbrush — the duplicated, wasted, redundant copies of your dependencies — from ever taking root.
