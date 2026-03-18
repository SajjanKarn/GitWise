# GitWise Implementation Guide

## Phase 1: Foundation (Week 1)

### 1.1 Project Setup

```bash
# Initialize Go module
go mod init github.com/user/gitwise

# Install CLI framework
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest

# Install UI libraries
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/bubbletea@latest

# Install git library
go get github.com/go-git/go-git/v5@latest

# Install testing
go get github.com/stretchr/testify@latest

# Create directory structure
mkdir -p cmd/gitwise
mkdir -p internal/{ai,analysis,cli,config,domain,git,output}
mkdir -p pkg/{ast,parser,util}
mkdir -p docs
mkdir -p testdata
```

### 1.2 Core Interfaces First

Define interfaces before implementations:

1. **`internal/git/repository.go`** - Git operations interface
2. **`internal/ai/client.go`** - LLM client interface
3. **`internal/analysis/analyzer.go`** - Analysis interface
4. **`internal/output/formatter.go`** - Output interface

### 1.3 Minimal Viable Commands

Start with the simplest command first:

```bash
# Order of implementation
1. gitwise version      # Trivial
2. gitwise explain      # Core feature
3. gitwise risk         # Pattern matching only
4. gitwise trace        # Requires AST parsing
5. gitwise why          # Requires git history
```

## Phase 2: Core Features (Week 2-3)

### 2.1 Git Adapter

```go
// internal/git/repository.go
package git

import "github.com/go-git/go-git/v5"

type GoGitRepository struct {
    repo *git.Repository
    path string
}

func OpenRepository(path string) (*GoGitRepository, error) {
    repo, err := git.PlainOpen(path)
    if err != nil {
        return nil, err
    }
    return &GoGitRepository{repo: repo, path: path}, nil
}
```

### 2.2 AI Client (Claude)

```go
// internal/ai/claude.go
package ai

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type ClaudeClient struct {
    apiKey string
    model  string
    client *http.Client
}

func (c *ClaudeClient) Analyze(ctx context.Context, prompt *Prompt) (*Response, error) {
    // Build request for Claude API
    // Handle streaming
    // Return response
}
```

### 2.3 Risk Detection Engine

```go
// internal/analysis/risk/detector.go
package risk

type RiskPattern struct {
    Name      string
    Pattern   *regexp.Regexp
    Category  RiskCategory
    Severity  int
    Extensions []string
}

var DefaultPatterns = []*RiskPattern{
    {
        Name:     "Auth Login Change",
        Pattern:  regexp.MustCompile(`(?i)(login|logout|authenticate|signin|signout)`),
        Category: RiskCategoryAuth,
        Severity: 7,
        Extensions: []string{".go", ".ts", ".js", ".py"},
    },
    // Add more patterns...
}
```

## Phase 3: Advanced Features (Week 4-5)

### 3.1 AST Parsing

Use tree-sitter for multi-language support:

```bash
# Install tree-sitter bindings
go get github.com/smacker/go-tree-sitter@latest
go get github.com/smacker/go-tree-sitter/go@latest
go get github.com/smacker/go-tree-sitter/typescript@latest
go get github.com/smacker/go-tree-sitter-python@latest
```

```go
// pkg/ast/parser.go
package ast

import tree_sitter "github.com/smacker/go-tree-sitter"

type ASTParser struct {
    parser *tree_sitter.Parser
    language *tree_sitter.Language
}

func (p *ASTParser) ParseFile(content []byte) (*tree_sitter.Node, error) {
    tree := p.parser.Parse(content, nil)
    return tree.RootNode(), nil
}

func (p *ASTParser) ExtractFunctions(node *tree_sitter.Node) []*Function {
    // Traverse AST and extract function definitions
}
```

### 3.2 Call Graph Builder

```go
// internal/analysis/callgraph/builder.go
package callgraph

type CallGraph struct {
    nodes map[string]*FunctionNode
    edges map[string][]*CallEdge
}

type FunctionNode struct {
    ID       string
    Name     string
    File     string
    Line     int
}

type CallEdge struct {
    From *FunctionNode
    To   *FunctionNode
    Type EdgeType
}

func (g *CallGraph) FindCallers(function string) []*FunctionNode {
    // Return all nodes that call the given function
}

func (g *CallGraph) FindCallees(function string) []*FunctionNode {
    // Return all nodes called by the given function
}
```

## Phase 4: Polish & Optimization (Week 6)

### 4.1 Caching Layer

```go
// internal/core/cache.go
package core

import (
    "encoding/json"
    "os"
    "path/filepath"
    "time"
)

type DiskCache struct {
    dir string
}

func (c *DiskCache) Get(key string) (interface{}, bool) {
    path := filepath.Join(c.dir, key+".json")
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, false
    }

    var entry CacheEntry
    json.Unmarshal(data, &entry)

    if time.Since(entry.Timestamp) > entry.TTL {
        os.Remove(path)
        return nil, false
    }

    return entry.Data, true
}

func (c *DiskCache) Set(key string, data interface{}, ttl time.Duration) error {
    entry := CacheEntry{
        Data:      data,
        Timestamp: time.Now(),
        TTL:       ttl,
    }

    jsonData, _ := json.Marshal(entry)
    path := filepath.Join(c.dir, key+".json")
    return os.WriteFile(path, jsonData, 0644)
}
```

### 4.2 Prompt Optimization

```go
// internal/ai/prompt.go
package ai

type PromptBuilder struct {
    maxTokens      int
    reservedTokens int
    strategy       CodeStrategy
}

type CodeStrategy int

const (
    // Include full file content
    StrategyFull CodeStrategy = iota
    // Summarize large files
    StrategySummary
    // Only include references
    StrategyReference
)

func (b *PromptBuilder) BuildForExplain(diff *Diff, astResults []*AST) *Prompt {
    // Calculate token budget
    codeBudget := b.maxTokens - b.reservedTokens

    // Apply strategy based on size
    if diff.TotalSize() > codeBudget/2 {
        b.strategy = StrategySummary
    }

    // Build optimized prompt
    // ...
}
```

## Phase 5: Integration & Testing (Week 7-8)

### 5.1 Testing Strategy

```go
// internal/git/repository_test.go
package git_test

func TestRepositoryDiff(t *testing.T) {
    // Setup: Create a temporary git repo
    // Execute: Create commits and get diff
    // Assert: Verify diff content
}

// Use testdata repository fixtures
// testdata/repos/simple-go/
// testdata/repos/monorepo/
// testdata/repos/with-history/
```

### 5.2 End-to-End Tests

```go
// cmd/e2e_test.go
package cmd_test

func TestExplainCommand(t *testing.T) {
    // Run gitwise explain on test repo
    // Verify output format
    // Verify no errors
}

func TestRiskCommand(t *testing.T) {
    // Run gitwise risk on test repo with risky changes
    // Verify risk detection
    // Verify output format
}
```

## Development Workflow

### Daily Development Cycle

1. **Morning**: Write test for the feature you're building
2. **Implement**: Write minimal code to pass the test
3. **Refactor**: Clean up and optimize
4. **Commit**: Conventional commit format
5. **Test**: Run full test suite

### Git Commit Convention

```bash
# Format
<type>(<scope>): <description>

# Types
feat:     New feature
fix:      Bug fix
refactor: Code refactoring
test:     Test additions
docs:     Documentation
chore:    Build/config/dependency

# Examples
feat(ai): add Claude API support
fix(risk): correct pattern matching for auth
refactor(ast): extract parser interface
test(git): add repository test fixtures
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/git

# Run with race detection
go test -race ./...

# Run benchmarks
go test -bench=. ./...
```

### Building

```bash
# Build for current platform
go build -o bin/gitwise cmd/gitwise/main.go

# Build for multiple platforms
make build-all

# Install globally
go install cmd/gitwise/main.go
```

## Configuration File

```yaml
# ~/.config/gitwise/config.yaml
ai_provider: claude
model: claude-3-5-sonnet-20241022
api_key: ${GITWISE_API_KEY}

output_format: pretty
color_output: true

default_branch: main

cache_enabled: true
cache_dir: ~/.cache/gitwise
cache_ttl: 3600

max_file_size: 1048576
context_window: 200000

risk_threshold: 5
```

## Environment Variables

```bash
# Required
export GITWISE_API_KEY="sk-ant-..."

# Optional
export GITWISE_AI_PROVIDER="claude"
export GITWISE_MODEL="claude-3-5-sonnet-20241022"
export GITWISE_OUTPUT_FORMAT="pretty"
export GITWISE_CACHE_ENABLED="true"
```

## Quick Start Commands

```bash
# Initialize a new repository
cd gitwise
go mod tidy

# Run tests
go test ./...

# Build
go build -o gitwise cmd/gitwise/main.go

# Test basic command
./gitwise version

# Test explain on current repo
./gitwise explain HEAD~5..HEAD

# Test risk on staged changes
./gitwise risk --staged

# Test a function
./gitwise trace "main"
```

## Performance Benchmarks

| Operation | Target | Strategy |
|-----------|--------|----------|
| `gitwise explain` | < 5s | Cache ASTs, parallel processing |
| `gitwise risk` | < 2s | Regex only, no LLM needed |
| `gitwise trace` | < 10s | Cached call graph |
| `gitwise why` | < 3s | Cached blame data |

## Next Steps After Foundation

1. **Add more risk patterns**: Security, performance, breaking changes
2. **Support more languages**: Python, TypeScript, Rust, Java
3. **Add output formats**: JSON, Markdown, HTML reports
4. **Add Git integration**: PR comments, GitHub actions
5. **Add local LLM support**: Ollama integration
6. **Add plugin system**: Custom risk detectors
