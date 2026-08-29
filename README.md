# agent-sync

Local background service for coordinating multiple coding agents on one machine.

## Problem

Agents running concurrently (in separate sessions/worktrees) step on each other: they
race on shared resources, and they pick random ports for dev servers so the operator
can never bookmark or refresh a stable URL.

## Design

A single long-running local service ("agent-syncd") plus a thin CLI ("agent-sync")
that agents shell out to. CLI is the interface of choice because every agent can
already run shell commands — no SDK integration required.

## Features

### 1. Mutex / resource locking

Classic named-lock semantics over arbitrary resource strings:

```sh
agent-sync lock <resource>      # block (or --wait/--timeout) until acquired
agent-sync unlock <resource>    # release
agent-sync locks                # list held locks (holder, age)
```

Considerations:
- Lock holder identity (pid/session id) so stale locks from dead agents can be
  reaped automatically.
- Timeouts / TTLs to avoid deadlock from crashed agents.
- Non-blocking `--try` mode.

### 2. Port registry

Projects claim local ports once and keep them, so a project's dev server is always
on the same port across agent runs:

```sh
agent-sync port claim <project>   # returns the project's stable port (assigns on first claim)
agent-sync port ls                # show project → port mapping
agent-sync port release <project>
```

Considerations:
- Deterministic-but-collision-free assignment from a configured range.
- Persistence across service restarts (registry on disk).
- Optional check that the port is actually free before handing it out.

## Status

Greenfield. Issues track the work; this repo is managed by an issue-lead agent herd.
