package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	riskThreshold int
)

var riskCmd = &cobra.Command{
	Use:   "risk [commit-range]",
	Short: "Flag risky changes (auth, payments, migrations)",
	Long: `Risk analyzes changes for potential risks and flags them.

Risk Categories:
  AUTH       - Authentication, authorization, permissions
  PAYMENT    - Checkout, webhooks, refunds, pricing
  DATABASE   - Migrations, schema changes, query modifications
  DEPENDENCY - Major version bumps, known vulnerabilities
  CONFIG     - Environment variables, secrets, config structure
  BREAKING   - API changes, contract modifications

Risk Levels:
  LOW      (0-2)   - Safe to deploy
  MEDIUM   (3-5)   - Review recommended
  HIGH     (6-8)   - Careful review required
  CRITICAL (9-10)  - Block deployment

Examples:
  gitwise risk                  # Risk analysis of uncommitted changes
  gitwise risk HEAD~3..HEAD     # Risk analysis of last 3 commits
  gitwise risk --threshold 7    # Only show high/critical risks`,
	Args: cobra.MaximumNArgs(1),
	RunE: runRisk,
}

func init() {
	rootCmd.AddCommand(riskCmd)
	riskCmd.Flags().IntVarP(&riskThreshold, "threshold", "t", 0, "Minimum risk level to show (0-10)")
}

func runRisk(cmd *cobra.Command, args []string) error {
	commitRange := "HEAD"
	if len(args) > 0 {
		commitRange = args[0]
	}

	fmt.Printf("⚠️  Analyzing risks in: %s\n", commitRange)
	if riskThreshold > 0 {
		fmt.Printf("   Showing risks ≥ %d\n", riskThreshold)
	}
	// TODO: Implement risk analysis logic
	return nil
}
