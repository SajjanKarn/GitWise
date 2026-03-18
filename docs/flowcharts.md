# GitWise Flowcharts

## 1. Main Command Flow

```mermaid
flowchart TD
    A[User invokes gitwise] --> B{Command Type}
    B -->|explain| C[explainCmd]
    B -->|risk| D[riskCmd]
    B -->|trace| E[traceCmd]
    B -->|why| F[whyCmd]

    C --> G[Parse Flags & Args]
    D --> G
    E --> G
    F --> G

    G --> H{Valid Repo?}
    H -->|No| I[Show Error: Not a git repo]
    H -->|Yes| J[Initialize Core Engine]

    J --> K{Command}
    K -->|explain| L[ExplainFlow]
    K -->|risk| M[RiskFlow]
    K -->|trace| N[TraceFlow]
    K -->|why| O[WhyFlow]

    L --> P[Format Output]
    M --> P
    N --> P
    O --> P

    P --> Q[Display to User]
    Q --> R[Exit]

    style A fill:#e1f5fe
    style Q fill:#c8e6c9
    style I fill:#ffcdd2
```

## 2. Explain Command Sequence

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Git
    participant Parser
    participant LLM
    participant Output

    User->>CLI: gitwise explain [commit-range]
    CLI->>Git: GetDiff(commitRange)
    Git-->>CLI: Raw diff output

    CLI->>Parser: ParseDiff(rawDiff)
    Parser->>Parser: Identify changed files
    Parser->>Parser: Extract function changes
    Parser->>Parser: Gather context (imports, types)
    Parser-->>CLI: ParsedChange{files, functions, context}

    CLI->>CLI: BuildPrompt(ParsedChange)
    Note over CLI: Optimize for context window

    CLI->>LLM: Analyze(prompt)
    Note over LLM: May stream response

    loop For each chunk
        LLM-->>CLI: analysisChunk
    end

    CLI->>Output: FormatAnalysis(response)
    Output-->>User: Formatted explanation
```

## 3. Risk Detection Flow

```mermaid
flowchart TD
    A[Start: gitwise risk] --> B[Get Changed Files]
    B --> C{Files Changed?}
    C -->|No| D[Display: No changes]
    C -->|Yes| E[Initialize RiskDetectors]

    E --> F1[AuthDetector]
    E --> F2[PaymentDetector]
    E --> F3[DatabaseDetector]
    E --> F4[DependencyDetector]
    E --> F5[ConfigDetector]

    F1 --> G[Aggregate Findings]
    F2 --> G
    F3 --> G
    F4 --> G
    F5 --> G

    G --> H[CalculateRiskScore]
    H --> I{Risk Level}
    I -->|0-2| J[LOW: Green]
    I -->|3-5| K[MEDIUM: Yellow]
    I -->|6-8| L[HIGH: Orange]
    I -->|9-10| M[CRITICAL: Red]

    J --> N[Display Report]
    K --> N
    L --> N
    M --> N

    N --> O[End]

    style J fill:#c8e6c9
    style K fill:#fff59d
    style L fill:#ffcc80
    style M fill:#ef9a9a
```

## 4. Trace Command Flow

```mermaid
flowchart TD
    A[Start: gitwise trace funcName] --> B[Parse Target Function]
    B --> C[Build Repository AST]
    C --> D[Build Call Graph]
    D --> E{Function Found?}

    E -->|No| F[Error: Function not found]
    E -->|Yes| G[Trace Relationships]

    G --> H[Find Callers - Who calls this?]
    G --> I[Find Callees - What does this call?]
    G --> J[Find Data Flow - What data flows through?]

    H --> K[Build Impact Map]
    I --> K
    J --> K

    K --> L[Impact Too Large?]
    L -->|Yes, >100 files| M[Summarize: High Impact]
    L -->|No| N[Detailed Report]

    M --> O[LLM Semantic Analysis]
    N --> O

    O --> P[Generate Output]
    P --> Q[Display Trace Report]
    Q --> R[End]

    style F fill:#ffcdd2
    style M fill:#fff59d
    style N fill:#c8e6c9
```

## 5. Why Command Flow

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Git
    participant LLM
    participant Output

    User->>CLI: gitwise why <file:line> or <file:function>
    CLI->>Git: Blame(file, line)
    Git-->>CLI: Commit history for lines

    CLI->>Git: GetCommitDetails(commits)
    Git-->>CLI: Full commit data

    CLI->>CLI: ExtractCommitMessages()
    Note over CLI: Find linked issues, PRs

    CLI->>CLI: BuildTimeline(commits)
    Note over CLI: Sort by date, group changes

    CLI->>LLM: ExplainHistory(timeline)
    Note over LLM: Synthesize rationale

    LLM-->>CLI: Historical explanation

    CLI->>Output: FormatWhyReport()
    Output-->>User: Timeline with explanations
```

## 6. Risk Detection Patterns

```mermaid
flowchart TD
    A[Code File] --> B{File Type}

    B -->|Auth/Security| C[AuthDetector]
    B -->|Payment| D[PaymentDetector]
    B -->|Database| E[DatabaseDetector]
    B -->|Config| F[ConfigDetector]
    B -->|Dependencies| G[DependencyDetector]
    B -->|Other| H[GenericDetector]

    C --> C1[Check: Login/Logout changes]
    C --> C2[Check: Permission modifications]
    C --> C3[Check: JWT/Token handling]
    C --> C4[Check: Password/credential code]
    C1 --> I[Score: 0-10]
    C2 --> I
    C3 --> I
    C4 --> I

    D --> D1[Check: Checkout flow]
    D --> D2[Check: Webhook handlers]
    D --> D3[Check: Refund logic]
    D --> D4[Check: Price calculations]
    D1 --> J[Score: 0-10]
    D2 --> J
    D3 --> J
    D4 --> J

    E --> E1[Check: Migration files]
    E --> E2[Check: Schema changes]
    E --> E3[Check: Query modifications]
    E --> E4[Check: Index changes]
    E1 --> K[Score: 0-10]
    E2 --> K
    E3 --> K
    E4 --> K

    F --> F1[Check: Environment vars]
    F --> F2[Check: Secret keys]
    F --> F3[Check: Config structure]
    F1 --> L[Score: 0-10]
    F2 --> L
    F3 --> L

    G --> G1[Check: Major version bumps]
    G --> G2[Check: Known vulnerabilities]
    G --> G3[Check: License changes]
    G1 --> M[Score: 0-10]
    G2 --> M
    G3 --> M

    H --> H1[Check: Test coverage]
    H --> H2[Check: Error handling]
    H --> H3[Check: Logging changes]
    H1 --> N[Score: 0-10]
    H2 --> N
    H3 --> N

    I --> O[Aggregate & Report]
    J --> O
    K --> O
    L --> O
    M --> O
    N --> O

    O --> P[Risk Report]

    style P fill:#ffcc80
```

## 7. System Architecture (Component View)

```mermaid
flowchart TB
    subgraph "CLI Layer"
        A[Root Command]
        B1[Explain]
        B2[Risk]
        B3[Trace]
        B4[Why]
    end

    subgraph "Core Layer"
        C[Engine]
        D[Context Builder]
        E[Cache Manager]
    end

    subgraph "Git Layer"
        F1[Repository]
        F2[Diff Parser]
        F3[History]
        F4[Blame]
    end

    subgraph "Analysis Layer"
        G1[Risk Detector]
        G2[AST Parser]
        G3[Call Graph]
        G4[Impact Analyzer]
    end

    subgraph "AI Layer"
        H1[Prompt Builder]
        H2[LLM Client]
        H3[Stream Handler]
    end

    subgraph "Output Layer"
        I1[Console Formatter]
        I2[JSON Formatter]
        I3[Markdown Formatter]
    end

    A --> C
    B1 --> C
    B2 --> C
    B3 --> C
    B4 --> C

    C --> D
    C --> E
    C --> F1
    C --> G1
    C --> H1

    D --> G2
    D --> G3

    F1 --> F2
    F1 --> F3
    F1 --> F4

    G1 --> G4
    G2 --> G3

    H1 --> H2
    H2 --> H3

    C --> I1
    C --> I2
    C --> I3

    style A fill:#e3f2fd
    style C fill:#fff3e0
    style H2 fill:#f3e5f5
```

## 8. Error Handling Flow

```mermaid
flowchart TD
    A[Operation Start] --> B{Git Repo Valid?}
    B -->|No| C[Error: Not in git repo]
    B -->|Yes| D{API Key Configured?}

    D -->|No| E[Error: Set GITWISE_API_KEY]
    D -->|Yes| F{Network Available?}

    F -->|No| G[Error: Network unavailable]
    F -->|Yes| H{Rate Limit OK?}

    H -->|No| I[Error: Rate limited, retry after]
    H -->|Yes| J{Context Window OK?}

    J -->|No| K[Warn: Truncated context]
    J -->|Yes| L[Proceed with Analysis]

    K --> L
    L --> M{Analysis Success?}

    M -->|No| N[Error: Analysis failed]
    M -->|Yes| O[Return Results]

    C --> P[Exit with error code]
    E --> P
    G --> P
    I --> P
    N --> P

    O --> Q[Exit with success]

    style C fill:#ffcdd2
    style E fill:#ffcdd2
    style G fill:#ffcdd2
    style I fill:#fff59d
    style K fill:#fff59d
    style O fill:#c8e6c9
```

## 9. Caching Strategy

```mermaid
flowchart TD
    A[Request] --> B{Cache Hit?}
    B -->|Yes| C[Return Cached]
    B -->|No| D[Perform Analysis]

    D --> E[Git Operations]
    D --> F[AST Parsing]
    D --> G[LLM Analysis]

    E --> H[Store in Cache]
    F --> H
    G --> H

    H --> I[Return Results]

    J[File Changed] --> K[Invalidate Cache]
    L[Commit Made] --> K
    M[Branch Switched] --> K

    K --> N[Clear Related Entries]

    style C fill:#c8e6c9
    style I fill:#c8e6c9
    style N fill:#fff59d
```

## 10. Parallel Processing Flow

```mermaid
flowchart LR
    A[N Changed Files] --> B{Batch Size}
    B --> C[Create Batches]
    C --> D[Batch 1]
    C --> E[Batch 2]
    C --> F[Batch N]

    D --> G[Worker 1]
    E --> H[Worker 2]
    F --> I[Worker N]

    G --> J[Results Channel]
    H --> J
    I --> J

    J --> K[Aggregate Results]
    K --> L[Final Output]

    style G fill:#e1f5fe
    style H fill:#e1f5fe
    style I fill:#e1f5fe
    style J fill:#c8e6c9
```

## Summary Table

| Command | Input | Processing | Output | Use Case |
|---------|-------|------------|--------|----------|
| `explain` | Commit range | Diff → Parse → LLM | Natural language summary | PR reviews, code understanding |
| `risk` | Commit range | Pattern matching → Score | Risk report with severity | Pre-deployment checks |
| `trace` | Function name | AST → Call graph → LLM | Impact visualization | Refactoring planning |
| `why` | File:line/function | Git blame → History → LLM | Historical timeline | Legacy code understanding |

## Performance Targets

| Operation | Target | Strategy |
|-----------|--------|----------|
| `explain` | < 5 seconds | Incremental parsing, smart caching |
| `risk` | < 2 seconds | Pattern matching, no LLM for common cases |
| `trace` | < 10 seconds | Cached AST, parallel graph building |
| `why` | < 3 seconds | Cached history, minimal LLM calls |
