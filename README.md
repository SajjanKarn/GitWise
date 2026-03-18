# GitWise - AI Git Assistant

> Think beyond "generate commit message" — understand your repo like a senior reviewer

GitWise is a CLI tool that provides intelligent analysis of git repositories using AI. It goes beyond basic commit message generation to offer deep code understanding, risk assessment, and historical context.

## Features

### 🔍 `gitwise explain`
Summarize diffs like a senior code reviewer
- High-level summary of changes
- Per-file explanations
- Potential complexities
- Suggestions for improvement

### ⚠️ `gitwise risk`
Flag risky changes before deployment
- **AUTH** - Authentication, authorization, permissions
- **PAYMENT** - Checkout, webhooks, refunds, pricing
- **DATABASE** - Migrations, schema changes, query modifications
- **DEPENDENCY** - Major version bumps, vulnerabilities
- **CONFIG** - Environment variables, secrets

### 🔗 `gitwise trace`
Show impact of a function across files
- Callers - Who calls this function
- Callees - What this function calls
- Impact - Files and modules affected
- Data flow - How data flows through

### 🤔 `gitwise why`
Explain why code exists using history
- Timeline of changes
- Author contributions
- Related issues/PRs
- AI-synthesized rationale

## Installation

```bash
# From source
go install github.com/sajjankarna/gitwise/cmd/gitwise@latest

# Or build locally
git clone https://github.com/sajjankarna/gitwise.git
cd gitwise
go build -o gitwise cmd/gitwise/main.go
```

## Quick Start

```bash
# Set up API key
export GITWISE_API_KEY="your-claude-api-key"

# Explain changes
gitwise explain HEAD~5..HEAD

# Check for risks
gitwise risk

# Trace a function
gitwise trace "main"

# Understand code history
gitwise why internal/auth/login.go:45
```

## Architecture

```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│   Explain   │   │    Risk     │   │   Trace     │   │    Why      │
└──────┬──────┘   └──────┬──────┘   └──────┬──────┘   └──────┬──────┘
       │                 │                 │                 │
       └─────────────────┼─────────────────┼─────────────────┘
                         │                 │
                  ┌──────▼──────┐          │
                  │   Core      │◄─────────┘
                  │   Engine    │
                  └──────┬──────┘
                         │
         ┌───────────────┼───────────────┐
         │               │               │
    ┌────▼────┐    ┌─────▼─────┐   ┌────▼────┐
    │   Git   │    │  Analysis │   │   AI    │
    │ Adapter │    │   Engine  │   │  Client │
    └─────────┘    └───────────┘   └─────────┘
```

See [docs/architecture.md](docs/architecture.md) for detailed architecture.

## Configuration

Create `~/.config/gitwise/config.yaml`:

```yaml
ai_provider: claude
model: claude-3-5-sonnet-20241022
api_key: ${GITWISE_API_KEY}

output_format: pretty
cache_enabled: true
risk_threshold: 5
```

## Development

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Build
go build -o bin/gitwise cmd/gitwise/main.go

# Run
./bin/gitwise explain HEAD~1..HEAD
```

## Roadmap

- [x] CLI skeleton with all commands
- [ ] Git adapter implementation
- [ ] Risk detection patterns
- [ ] AST parsing and call graphs
- [ ] Claude API integration
- [ ] Output formatters (JSON, Markdown)
- [ ] Caching layer
- [ ] Test fixtures

## License

MIT
