# GitWise - AI Git Assistant Architecture

## Overview

GitWise is a CLI tool that provides intelligent analysis of git repositories using AI. It goes beyond basic commit message generation to offer deep code understanding, risk assessment, and historical context.

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              GitWise CLI                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐    │
│  │   Command   │   │   Command   │   │   Command   │   │   Command   │    │
│  │   Explain   │   │    Risk     │   │   Trace     │   │    Why      │    │
│  └──────┬──────┘   └──────┬──────┘   └──────┬──────┘   └──────┬──────┘    │
│         │                 │                 │                 │            │
│         └─────────────────┼─────────────────┼─────────────────┘            │
│                           │                 │                              │
│                    ┌──────▼──────┐          │                              │
│                    │   Core      │◄─────────┘                              │
│                    │   Engine    │                                         │
│                    └──────┬──────┘                                         │
│                           │                                                 │
│         ┌─────────────────┼─────────────────┐                               │
│         │                 │                 │                               │
│    ┌────▼────┐      ┌─────▼─────┐    ┌─────▼─────┐                         │
│    │   Git   │      │  Analysis │    │   AI/LLM  │                         │
│    │ Adapter │      │   Engine  │    │  Client   │                         │
│    └────┬────┘      └─────┬─────┘    └─────┬─────┘                         │
│         │                  │                  │                             │
└─────────┼──────────────────┼──────────────────┼─────────────────────────────┘
          │                  │                  │
          ▼                  ▼                  ▼
    ┌──────────┐      ┌──────────┐      ┌──────────┐
    │   Git    │      │  Code    │      │  Claude  │
    │  Repo    │      │  Parser  │      │   API    │
    └──────────┘      └──────────┘      └──────────┘
```

## Core Components

### 1. CLI Layer (`cmd/`)

```
cmd/
├── root.go           # Root command, global flags
├── explain.go        # git explain command
├── risk.go           # git risk command
├── trace.go          # git trace <function> command
├── why.go            # git why command
└── version.go        # version command
```

**Responsibilities:**
- Parse command-line arguments
- Validate inputs
- Invoke appropriate use cases
- Format and display output

### 2. Core Engine (`internal/core/`)

```
internal/core/
├── engine.go         # Main orchestration engine
├── context.go        # Repository context builder
└── analyzer.go       # Analysis coordinator
```

**Responsibilities:**
- Coordinate between subsystems
- Build repository context
- Manage analysis pipeline
- Cache results

### 3. Git Adapter (`internal/git/`)

```
internal/git/
├── repository.go     # Repo operations
├── diff.go           # Diff parsing
├── history.go        # Commit history
├── blame.go          # File blame
├── branch.go         # Branch operations
└── tree.go           # File tree traversal
```

**Responsibilities:**
- Execute git commands
- Parse git output
- Abstract git complexity
- Support multiple git providers

### 4. Analysis Engine (`internal/analysis/`)

```
internal/analysis/
├── risk/
│   ├── detector.go       # Risk pattern detection
│   ├── auth.go           # Auth/security analyzer
│   ├── database.go       # Migration/analyzer
│   ├── payment.go        # Payment code analyzer
│   └── scoring.go        # Risk scoring algorithm
├── impact/
│   ├── tracer.go         # Function impact tracing
│   ├── callgraph.go      # Call graph builder
│   └── dependency.go     # Dependency analyzer
├── history/
│   ├── explainer.go      # History explainer
│   └── reasoner.go       # Code reasoning from history
└── parser/
    ├── ast.go            # AST builder
    ├── languages.go      # Language-specific parsers
    └── extractor.go      # Code element extractor
```

**Responsibilities:**
- Parse code into ASTs
- Build call graphs
- Detect risk patterns
- Trace function dependencies
- Analyze git history

### 5. AI/LLM Client (`internal/ai/`)

```
internal/ai/
├── client.go         # LLM client interface
├── claude.go         # Claude API implementation
├── openai.go         # OpenAI API implementation
├── prompt.go         # Prompt builder
├── context.go        # Context window manager
└── stream.go         # Streaming response handler
```

**Responsibilities:**
- Interact with LLM APIs
- Build optimized prompts
- Manage context windows
- Handle streaming responses
- Token counting/management

### 6. Domain Models (`internal/domain/`)

```
internal/domain/
├── repository.go     # Repository model
├── change.go         # Change/diff model
├── risk.go           # Risk assessment model
├── trace.go          # Trace result model
├── code.go           # Code element models
└── history.go        # Historical analysis model
```

### 7. Output Formatters (`internal/output/`)

```
internal/output/
├── formatter.go      # Formatter interface
├── pretty.go         # Pretty console output
├── json.go           # JSON output
├── markdown.go       # Markdown output
└── colors.go         # Color schemes
```

### 8. Configuration (`internal/config/`)

```
internal/config/
├── config.go         # Config loader
├── defaults.go       # Default values
└── env.go            # Environment variable handling
```

## Data Flow Diagrams

### Command: `git explain`

```
┌─────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     ┌─────────┐
│  User   │────▶│    CLI     │────▶│  Git     │────▶│  Parser  │────▶│   LLM   │
│Command  │     │   Layer    │     │ Adapter  │     │          │     │ Client  │
└─────────┘     └────────────┘     └──────────┘     └──────────┘     └────┬────┘
                                                                             │
                                                                             │
     ┌──────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     │
     │  User   │◀────│   Output   │◀────│ Response │◀────│ Analysis │◀────┘
     │  Sees   │     │ Formatter  │     │ Parser  │     │          │
     └─────────┘     └────────────┘     └──────────┘     └──────────┘
```

**Steps:**
1. User runs `gitwise explain` (with optional commit range)
2. Git Adapter fetches diff using `git diff`
3. Parser extracts changed files, functions, and context
4. LLM Client builds optimized prompt with code context
5. LLM returns analysis
6. Response Parser extracts structured data
7. Output Formatter displays to user

### Command: `git risk`

```
┌─────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐
│  User   │────▶│    CLI     │────▶│  Git     │────▶│   Risk   │
│Command  │     │   Layer    │     │ Adapter  │     │ Detector │
└─────────┘     └────────────┘     └──────────┘     └────┬─────┘
                                                           │
     ┌──────────┐     ┌────────────┐     ┌──────────┐     │
     │  User   │◀────│   Output   │◀────│   Score  │◀────┘
     │  Sees   │     │ Formatter  │     │  Engine  │
     └─────────┘     └────────────┘     └──────────┘
```

**Steps:**
1. Git Adapter fetches changed files
2. Risk Detector scans for patterns:
   - Auth changes (login, permissions, JWT)
   - Payment code (checkout, webhooks)
   - Database migrations
   - Environment/credential access
   - Dependency updates
3. Score Engine calculates risk level (Low/Medium/High/Critical)
4. Each risk is categorized with severity
5. Output displays findings with color coding

### Command: `git trace <function>`

```
┌─────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  User   │────▶│    CLI     │────▶│    AST   │────▶│   Call   │────▶│   LLM    │
│Command  │     │   Layer    │     │  Parser  │     │  Graph   │     │ Client   │
└─────────┘     └────────────┘     └──────────┘     └──────────┘     └────┬─────┘
                                                                             │
     ┌──────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     │
     │  User   │◀────│   Output   │◀────│  Impact  │◀────│ Analysis │◀────┘
     │  Sees   │     │ Formatter  │     │  Report  │     │          │
     └─────────┘     └────────────┘     └──────────┘     └──────────┘
```

**Steps:**
1. Parse repository code into AST
2. Build call graph starting from target function
3. Trace upstream callers and downstream callees
4. Identify impacted files and modules
5. LLM provides semantic analysis of impact
6. Generate visualization or textual report

### Command: `git why`

```
┌─────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     ┌──────────┐
│  User   │────▶│    CLI     │────▶│    Git   │────▶│  Commit  │────▶│   LLM    │
│Command  │     │   Layer    │     │  Blame   │     │ History  │     │ Client   │
└─────────┘     └────────────┘     └──────────┘     └──────────┘     └────┬─────┘
                                                                             │
     ┌──────────┐     ┌────────────┐     ┌──────────┐     ┌──────────┐     │
     │  User   │◀────│   Output   │◀────│  Reason  │◀────│ Analysis │◀────┘
     │  Sees   │     │ Formatter  │     │ Builder  │     │          │
     └─────────┘     └────────────┘     └──────────┘     └──────────┘
```

**Steps:**
1. Git Blame finds commits that modified the code
2. Git History retrieves commit messages and PR discussions
3. Extract related issues/tickets from commit messages
4. LLM synthesizes history into explanation
5. Present timeline of changes with rationale

## Technology Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| CLI | `cobra`, `pflag` | Industry standard, POSIX-compliant flags |
| Git | `go-git` library | Pure Go, no git dependency, works everywhere |
| AST Parsing | `golang.org/x/tools/go/*` | Native Go AST, other languages via tree-sitter |
| LLM | Anthropic Claude API | Best for code analysis, large context |
| Output | `lipgloss`, `bubbletea` | Beautiful terminal UI, streaming support |
| Config | `viper` | Multi-format config, environment variables |
| Testing | `testify` | Assertions, mocking, suites |
| CI | GitHub Actions | Standard for Go projects |

## Project Structure

```
gitwise/
├── cmd/
│   └── gitwise/
│       └── main.go              # Entry point
├── internal/
│   ├── ai/                      # LLM integrations
│   ├── analysis/                # Analysis engines
│   ├── cli/                     # CLI commands
│   ├── config/                  # Configuration
│   ├── domain/                  # Domain models
│   ├── git/                     # Git operations
│   └── output/                  # Output formatting
├── pkg/
│   ├── ast/                     # Shared AST utilities
│   ├── parser/                  # Code parser utilities
│   └── util/                    # Common utilities
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── .gitignore
```

## Key Design Decisions

### 1. Interface-Based Design
```go
// internal/ai/client.go
type LLMClient interface {
    Analyze(ctx context.Context, prompt string) (string, error)
    AnalyzeStream(ctx context.Context, prompt string) (<-chan string, error)
    CountTokens(text string) int
}
```
Allows switching between LLM providers without changing business logic.

### 2. Context-Aware Prompts
```go
// internal/ai/prompt.go
type PromptBuilder struct {
    maxTokens      int
    reservedTokens int
    codeStrategy   CodeStrategy // Full vs Summary vs References
}
```
Optimizes prompts for different analysis types and context windows.

### 3. Caching Layer
```go
// internal/core/cache.go
type Cache interface {
    Get(key string) (interface{}, bool)
    Set(key string, value interface{}, ttl time.Duration)
    Invalidate(pattern string)
}
```
Casts analysis results to avoid redundant API calls.

### 4. Streaming Support
```go
// internal/ai/stream.go
type StreamProcessor interface {
    OnChunk(chunk string)
    OnComplete()
    OnError(err error)
}
```
Provides real-time feedback for long-running analyses.

## Extension Points

1. **Custom Risk Detectors**: Plugin system for domain-specific risks
2. **Language Parsers**: Add new languages via tree-sitter grammars
3. **Output Formats**: Custom formatters (HTML, PDF, etc.)
4. **Git Integrations**: GitHub, GitLab, Bitbucket PR comments
5. **LLM Providers**: Easy to add new AI providers

## Performance Considerations

1. **Parallel Analysis**: Process multiple files concurrently
2. **Incremental Parsing**: Only reparse changed files
3. **Smart Caching**: Cache ASTs, call graphs, and LLM results
4. **Token Optimization**: Summarize large files, focus on changed code
5. **Streaming**: Show results as they arrive

## Security Considerations

1. **API Key Storage**: Never log API keys, use keychain
2. **Code Privacy**: Option for local LLMs (Ollama, etc.)
3. **Git Filtering**: Respect .gitignore, .gitwiseignore
4. **Sandboxing**: Optional containerized execution
