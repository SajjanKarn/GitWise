# GitWise API Design

## Core Interfaces

### Git Repository Interface

```go
package git

import (
    "context"
    "time"
)

// Repository represents a git repository
type Repository interface {
    // Path returns the repository path
    Path() string

    // Head returns the current HEAD commit
    Head(ctx context.Context) (*Commit, error)

    // Diff returns changes between two revisions
    Diff(ctx context.Context, from, to string) (*Diff, error)

    // Blame returns blame information for a file
    Blame(ctx context.Context, path string, line int) (*BlameResult, error)

    // Log returns commit history
    Log(ctx context.Context, opts LogOptions) ([]*Commit, error)

    // Files returns all tracked files
    Files(ctx context.Context) ([]string, error)

    // FileAt returns file content at a specific revision
    FileAt(ctx context.Context, path, revision string) ([]byte, error)
}

// Commit represents a git commit
type Commit struct {
    Hash      string
    Author    string
    Email     string
    Date      time.Time
    Message   string
    Parents   []string
    Files     []string
}

// Diff represents git diff output
type Diff struct {
    From      string
    To        string
    Files     []*FileDiff
}

// FileDiff represents changes to a single file
type FileDiff struct {
    Path         string
    OldPath      string
    Status       FileStatus
    Additions    int
    Deletions    int
    Hunks        []*Hunk
}

type FileStatus string

const (
    StatusAdded    FileStatus = "A"
    StatusModified FileStatus = "M"
    StatusDeleted  FileStatus = "D"
    StatusRenamed  FileStatus = "R"
    StatusCopied   FileStatus = "C"
)

// BlameResult represents git blame output
type BlameResult struct {
    Lines      []*BlameLine
}

type BlameLine struct {
    LineNumber int
    Content    string
    Commit     *Commit
}
```

### Analysis Engine Interface

```go
package analysis

import (
    "context"
)

// Analyzer performs code analysis
type Analyzer interface {
    // Explain generates a natural language explanation of changes
    Explain(ctx context.Context, diff *git.Diff) (*Explanation, error)

    // RiskAnalysis assesses the risk level of changes
    RiskAnalysis(ctx context.Context, diff *git.Diff) (*RiskReport, error)

    // Trace traces the impact of a function across the codebase
    Trace(ctx context.Context, function string) (*TraceResult, error)

    // Why explains why code exists based on history
    Why(ctx context.Context, path string, line int) (*WhyResult, error)
}

// Explanation is the result of an explain operation
type Explanation struct {
    Summary     string
    Changes     []*ChangeExplanation
    Complexities []string
    Suggestions []string
}

type ChangeExplanation struct {
    File        string
    Type        string
    Description string
}

// RiskReport is the result of a risk analysis
type RiskReport struct {
    OverallScore int    // 0-10
    Level        RiskLevel
    Findings     []*RiskFinding
}

type RiskLevel string

const (
    RiskLevelLow      RiskLevel = "LOW"
    RiskLevelMedium   RiskLevel = "MEDIUM"
    RiskLevelHigh     RiskLevel = "HIGH"
    RiskLevelCritical RiskLevel = "CRITICAL"
)

type RiskFinding struct {
    Category    RiskCategory
    Severity    int  // 0-10
    Description string
    Location    string
    Evidence    []string
}

type RiskCategory string

const (
    RiskCategoryAuth       RiskCategory = "AUTH"
    RiskCategoryPayment    RiskCategory = "PAYMENT"
    RiskCategoryDatabase   RiskCategory = "DATABASE"
    RiskCategoryDependency RiskCategory = "DEPENDENCY"
    RiskCategoryConfig     RiskCategory = "CONFIG"
    RiskCategoryBreaking   RiskCategory = "BREAKING"
)

// TraceResult is the result of a trace operation
type TraceResult struct {
    Function    *FunctionInfo
    Callers     []*FunctionInfo
    Callees     []*FunctionInfo
    DataFlow    []*DataFlowPath
    Impact      *ImpactSummary
}

type FunctionInfo struct {
    Name       string
    File       string
    Line       int
    Signature  string
}

type DataFlowPath struct {
    From *FunctionInfo
    To   *FunctionInfo
    Type string
}

type ImpactSummary struct {
    FilesAffected    int
    FunctionsAffected int
    Modules          []string
    RiskLevel        RiskLevel
}

// WhyResult is the result of a why operation
type WhyResult struct {
    CodeSnippet   string
    Timeline      []*HistoricalEntry
    Rationale     string
    RelatedIssues []string
}

type HistoricalEntry struct {
    Date        time.Time
    Commit      *git.Commit
    Description string
    Author      string
}
```

### LLM Client Interface

```go
package ai

import (
    "context"
)

// Client interacts with LLM APIs
type Client interface {
    // Analyze sends a prompt and returns the complete response
    Analyze(ctx context.Context, prompt *Prompt) (*Response, error)

    // AnalyzeStream sends a prompt and streams the response
    AnalyzeStream(ctx context.Context, prompt *Prompt) (<-chan StreamChunk, error)

    // CountTokens estimates token count for text
    CountTokens(text string) int
}

// Prompt represents an LLM prompt with context
type Prompt struct {
    System      string
    User        string
    Context     []*CodeContext
    MaxTokens   int
    Temperature float64
}

type CodeContext struct {
    File    string
    Content string
    Type    ContextType
}

type ContextType string

const (
    ContextTypeDiff       ContextType = "diff"
    ContextTypeFullFile   ContextType = "full_file"
    ContextTypeFunction   ContextType = "function"
    ContextTypeModule     ContextType = "module"
    ContextTypeCommitMsg  ContextType = "commit_message"
)

// Response is the LLM response
type Response struct {
    Content      string
    TokensUsed   int
    Model        string
    FinishReason string
}

// StreamChunk represents a streaming response chunk
type StreamChunk struct {
    Content string
    Done    bool
    Error   error
}

// Provider represents an LLM provider
type Provider string

const (
    ProviderClaude  Provider = "claude"
    ProviderOpenAI  Provider = "openai"
    ProviderLocal   Provider = "local"
)
```

### Output Formatter Interface

```go
package output

import (
    "io"
)

// Formatter formats analysis results for output
type Formatter interface {
    // FormatExplanation formats an explanation result
    FormatExplanation(w io.Writer, exp *analysis.Explanation) error

    // FormatRisk formats a risk report
    FormatRisk(w io.Writer, risk *analysis.RiskReport) error

    // FormatTrace formats a trace result
    FormatTrace(w io.Writer, trace *analysis.TraceResult) error

    // FormatWhy formats a why result
    FormatWhy(w io.Writer, why *analysis.WhyResult) error

    // FormatError formats an error message
    FormatError(w io.Writer, err error) error
}

// Format represents output format
type Format string

const (
    FormatPretty  Format = "pretty"
    FormatJSON    Format = "json"
    FormatMarkdown Format = "markdown"
    FormatHTML    Format = "html"
)
```

## Service Layer

```go
package core

import (
    "context"
    "github.com/user/gitwise/internal/ai"
    "github.com/user/gitwise/internal/analysis"
    "github.com/user/gitwise/internal/git"
    "github.com/user/gitwise/internal/output"
)

// Engine orchestrates the analysis workflow
type Engine struct {
    git       git.Repository
    analyzer  analysis.Analyzer
    ai        ai.Client
    formatter output.Formatter
    cache     Cache
}

// EngineConfig configures the engine
type EngineConfig struct {
    GitPath      string
    AIProvider   ai.Provider
    APIKey       string
    Model        string
    OutputFormat output.Format
    CacheEnabled bool
}

// NewEngine creates a new analysis engine
func NewEngine(ctx context.Context, cfg *EngineConfig) (*Engine, error) {
    // Initialize components
    repo, err := git.OpenRepository(cfg.GitPath)
    if err != nil {
        return nil, err
    }

    aiClient, err := ai.NewClient(cfg.AIProvider, cfg.APIKey, ai.Config{
        Model: cfg.Model,
    })
    if err != nil {
        return nil, err
    }

    analyzer := analysis.NewAnalyzer(repo, aiClient)

    formatter := output.NewFormatter(cfg.OutputFormat)

    var cache Cache
    if cfg.CacheEnabled {
        cache = NewDiskCache()
    }

    return &Engine{
        git:       repo,
        analyzer:  analyzer,
        ai:        aiClient,
        formatter: formatter,
        cache:     cache,
    }, nil
}

// Explain runs an explain analysis
func (e *Engine) Explain(ctx context.Context, opts ExplainOptions) (*analysis.Explanation, error) {
    // Check cache
    if e.cache != nil {
        if cached, found := e.cache.Get(opts.CacheKey()); found {
            return cached.(*analysis.Explanation), nil
        }
    }

    // Get diff
    diff, err := e.git.Diff(ctx, opts.From, opts.To)
    if err != nil {
        return nil, err
    }

    // Run analysis
    result, err := e.analyzer.Explain(ctx, diff)
    if err != nil {
        return nil, err
    }

    // Cache result
    if e.cache != nil {
        e.cache.Set(opts.CacheKey(), result, defaultCacheTTL)
    }

    return result, nil
}

// RiskAnalysis runs a risk analysis
func (e *Engine) RiskAnalysis(ctx context.Context, opts RiskOptions) (*analysis.RiskReport, error) {
    diff, err := e.git.Diff(ctx, opts.From, opts.To)
    if err != nil {
        return nil, err
    }

    return e.analyzer.RiskAnalysis(ctx, diff)
}

// Trace runs a function trace
func (e *Engine) Trace(ctx context.Context, function string) (*analysis.TraceResult, error) {
    return e.analyzer.Trace(ctx, function)
}

// Why runs a historical analysis
func (e *Engine) Why(ctx context.Context, path string, line int) (*analysis.WhyResult, error) {
    blame, err := e.git.Blame(ctx, path, line)
    if err != nil {
        return nil, err
    }

    return e.analyzer.Why(ctx, path, line)
}
```

## Configuration

```go
package config

import (
    "os"
    "github.com/spf13/viper"
)

// Config holds application configuration
type Config struct {
    // AI Provider
    AIProvider string `mapstructure:"ai_provider"`
    APIKey     string `mapstructure:"api_key"`
    Model      string `mapstructure:"model"`

    // Output
    OutputFormat string `mapstructure:"output_format"`
    ColorOutput  bool   `mapstructure:"color_output"`

    // Git
    RepoPath     string `mapstructure:"repo_path"`
    DefaultBranch string `mapstructure:"default_branch"`

    // Cache
    CacheEnabled  bool   `mapstructure:"cache_enabled"`
    CacheDir      string `mapstructure:"cache_dir"`
    CacheTTL      int    `mapstructure:"cache_ttl"`

    // Analysis
    MaxFileSize   int64  `mapstructure:"max_file_size"`
    ContextWindow int    `mapstructure:"context_window"`

    // Risk Detection
    RiskThreshold int    `mapstructure:"risk_threshold"`
}

// Load loads configuration from file and environment
func Load() (*Config, error) {
    v := viper.New()

    // Set defaults
    setDefaults(v)

    // Read config file
    v.SetConfigName("gitwise")
    v.SetConfigType("yaml")
    v.AddConfigPath("$HOME/.config/gitwise")
    v.AddConfigPath(".")
    v.ReadInConfig()

    // Environment variables
    v.SetEnvPrefix("GITWISE")
    v.AutomaticEnv()

    var cfg Config
    if err := v.Unmarshal(&cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}

func setDefaults(v *viper.Viper) {
    v.SetDefault("ai_provider", "claude")
    v.SetDefault("model", "claude-3-5-sonnet-20241022")
    v.SetDefault("output_format", "pretty")
    v.SetDefault("color_output", true)
    v.SetDefault("default_branch", "main")
    v.SetDefault("cache_enabled", true)
    v.SetDefault("cache_dir", "$HOME/.cache/gitwise")
    v.SetDefault("cache_ttl", 3600)
    v.SetDefault("max_file_size", 1048576) // 1MB
    v.SetDefault("context_window", 200000)
    v.SetDefault("risk_threshold", 5)
}
```

## CLI Command Structure

```go
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/user/gitwise/internal/core"
)

// Root command
var rootCmd = &cobra.Command{
    Use:   "gitwise",
    Short: "AI Git Assistant",
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        // Initialize engine
        engine, err := core.NewEngine(cmd.Context(), &core.EngineConfig{
            GitPath:      ".",
            AIProvider:   ai.Provider(cfg.AIProvider),
            APIKey:       cfg.APIKey,
            Model:        cfg.Model,
            OutputFormat: output.Format(cfg.OutputFormat),
            CacheEnabled: cfg.CacheEnabled,
        })
        if err != nil {
            return err
        }
        cmd.SetContext(context.WithValue(cmd.Context(), "engine", engine))
        return nil
    },
}

// Explain command
var explainCmd = &cobra.Command{
    Use:   "explain [commit-range]",
    Short: "Explain changes like a senior reviewer",
    Args:  cobra.MaximumNArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        engine := cmd.Context().Value("engine").(*core.Engine)

        opts := core.ExplainOptions{
            From: args[0],
            To:   "HEAD",
        }

        result, err := engine.Explain(cmd.Context(), opts)
        if err != nil {
            return err
        }

        return engine.Format(cmd.OutOrStdout(), result)
    },
}

// Risk command
var riskCmd = &cobra.Command{
    Use:   "risk [commit-range]",
    Short: "Flag risky changes (auth, payments, migrations)",
    Args:  cobra.MaximumNArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        engine := cmd.Context().Value("engine").(*core.Engine)

        opts := core.RiskOptions{
            From: args[0],
            To:   "HEAD",
        }

        result, err := engine.RiskAnalysis(cmd.Context(), opts)
        if err != nil {
            return err
        }

        return engine.FormatRisk(cmd.OutOrStdout(), result)
    },
}

// Trace command
var traceCmd = &cobra.Command{
    Use:   "trace <function>",
    Short: "Show impact of a function across files",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        engine := cmd.Context().Value("engine").(*core.Engine)

        result, err := engine.Trace(cmd.Context(), args[0])
        if err != nil {
            return err
        }

        return engine.FormatTrace(cmd.OutOrStdout(), result)
    },
}

// Why command
var whyCmd = &cobra.Command{
    Use:   "why <file:line> or <file:function>",
    Short: "Explain why code exists using history",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        engine := cmd.Context().Value("engine").(*core.Engine)

        // Parse file:line or file:function
        path, lineOrFunc := parseLocation(args[0])

        result, err := engine.Why(cmd.Context(), path, lineOrFunc)
        if err != nil {
            return err
        }

        return engine.FormatWhy(cmd.OutOrStdout(), result)
    },
}
```
