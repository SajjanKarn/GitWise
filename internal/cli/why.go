package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var (
	showTimeline bool
	includePRs   bool
)

var whyCmd = &cobra.Command{
	Use:   "why <file:line> | <file:function>",
	Short: "Explain why code exists using history",
	Long: `Why analyzes git history to explain the rationale behind code.

It shows:
  📅 Timeline    - When and why the code was introduced
  👤 Authors     - Who contributed to this code
  🔗 References  - Related issues, PRs, tickets
  💡 Rationale   - AI-synthesized explanation

Examples:
  gitwise why internal/auth/login.go:45     # Why this line?
  gitwise why UserService.Authenticate      # Why this function?
  gitwise why --timeline main.go:main       # Show full timeline
  gitwise why --prs pkg/payment/checkout.go  # Include PR discussions`,
	Args: cobra.ExactArgs(1),
	RunE: runWhy,
}

func init() {
	rootCmd.AddCommand(whyCmd)
	whyCmd.Flags().BoolVarP(&showTimeline, "timeline", "t", false, "Show full timeline of changes")
	whyCmd.Flags().BoolVarP(&includePRs, "prs", "p", false, "Include PR/discussion references")
}

func runWhy(cmd *cobra.Command, args []string) error {
	location := args[0]

	// Parse location (file:line or file:function)
	parts := strings.SplitN(location, ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid location format. Use <file:line> or <file:function>")
	}

	file := parts[0]
	target := parts[1]

	fmt.Printf("🤔 Why: %s:%s\n", file, target)
	// TODO: Implement why logic
	return nil
}
