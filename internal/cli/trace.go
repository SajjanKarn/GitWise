package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	impactDepth int
	showFull    bool
)

var traceCmd = &cobra.Command{
	Use:   "trace <function>",
	Short: "Show impact of a function across files",
	Long: `Trace analyzes the impact of a function throughout the codebase.

It builds a call graph showing:
  🔼 Callers   - Functions that call this function
  🔽 Callees   - Functions that this function calls
  📊 Impact    - Files and modules affected by changes
  🔄 DataFlow  - How data flows through the function

Examples:
  gitwise trace main           # Trace main function
  gitwise trace UserService    # Trace UserService methods
  gitwise trace --depth 3 foo  # Limit trace depth
  gitwise trace --full bar     # Show full call graph`,
	Args: cobra.ExactArgs(1),
	RunE: runTrace,
}

func init() {
	rootCmd.AddCommand(traceCmd)
	traceCmd.Flags().IntVarP(&impactDepth, "depth", "d", 2, "Maximum depth to trace (0=unlimited)")
	traceCmd.Flags().BoolVarP(&showFull, "full", "f", false, "Show full call graph (not just direct)")
}

func runTrace(cmd *cobra.Command, args []string) error {
	functionName := args[0]

	fmt.Printf("🔗 Tracing function: %s\n", functionName)
	if impactDepth > 0 {
		fmt.Printf("   Depth: %d levels\n", impactDepth)
	}
	// TODO: Implement trace logic
	return nil
}
