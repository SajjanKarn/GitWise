package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var explainCmd = &cobra.Command{
	Use:   "explain [commit-range]",
	Short: "Summarize diffs like a senior code reviewer",
	Long: `Explain generates a natural language summary of git changes.

The analysis includes:
- High-level summary of changes
- Per-file explanations
- Potential complexities
- Suggestions for improvement

Examples:
  gitwise explain                  # Explain uncommitted changes
  gitwise explain HEAD~5..HEAD     # Explain last 5 commits
  gitwise explain main..feature    # Explain feature branch`,
	Args: cobra.MaximumNArgs(1),
	RunE: runExplain,
}

func init() {
	rootCmd.AddCommand(explainCmd)
}

func runExplain(cmd *cobra.Command, args []string) error {
	commitRange := "HEAD"
	if len(args) > 0 {
		commitRange = args[0]
	}

	fmt.Printf("🔍 Analyzing changes in: %s\n", commitRange)
	// TODO: Implement explain logic
	return nil
}
