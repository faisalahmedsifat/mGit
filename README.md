# mGit: Multi-Agent Git Orchestrator

mGit is a command-line tool designed to orchestrate multiple AI coding agents working concurrently on the same repository. It provides isolation, visibility, and a sophisticated tiered merge engine to consolidate their work.

## Features

- **Agent Isolation**: Each agent works in its own namespaced Git ref and isolated physical worktree.
- **Cross-Agent Visibility**: Easily list agents, check their status, and diff their work against each other or the main branch.
- **3-Tier Merge Engine**:
    - **Tier 1 (Auto)**: Line-based 3-way merge for non-overlapping changes.
    - **Tier 2 (Structured)**: Key-level JSON merge for concurrent configuration edits.
    - **Tier 3 (Escalate)**: Automated conflict marker injection for overlapping source code modifications.
- **Conflict Tracking**: Unique conflict IDs and metadata tracking for unresolvable overlaps.

## Installation

### Prerequisites
- Go 1.24 or later.
- Git installed and in your PATH.

### From Source
```bash
git clone https://github.com/faisalahmedsifat/mgit.git
cd mgit
make install
./bin/mgit --help
```

`make install` installs the binary to `./bin/mgit` by default. Override the destination with `GOBIN=/your/bin make install` if you want it on your PATH.

## Quick Start

1. **Initialize a repository**:
   ```bash
   mgit init
   ```

2. **Add agents**:
   ```bash
   mgit agent init agent-backend
   mgit agent init agent-frontend
   ```

3. **Work in isolation**:
   ```bash
   cd agents/agent-backend
   # make some commits...
   ```

4. **Review progress**:
   ```bash
   mgit agent list
   mgit diff agent-backend                # Diff agent against main branch
   mgit diff agent-backend agent-frontend # Diff two agents against each other
   ```

5. **Merge work**:
   ```bash
   mgit merge agent-backend agent-frontend --into main
   ```

## Documentation

- [Contributing Guide](CONTRIBUTING.md)
- [License](LICENSE)

## License
MIT
