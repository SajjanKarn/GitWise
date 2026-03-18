package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gitwise",
	Short: "AI Git Assistant - Understand your repo like a senior reviewer",
	Long: `GitWise is a CLI tool that provides intelligent analysis of git repositories.

Commands:
  explain    Summarize diffs like a senior code reviewer
  risk       Flag risky changes (auth, payments, migrations)
  trace      Show impact of a function across files
  why        Explain why code exists using history`,
	Version: "0.1.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Config flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.config/gitwise/config.yaml)")

	// AI Provider
	rootCmd.PersistentFlags().String("ai-provider", "claude", "AI provider to use (claude, openai, local)")
	_ = viper.BindPFlag("ai_provider", rootCmd.PersistentFlags().Lookup("ai-provider"))

	// Model
	rootCmd.PersistentFlags().String("model", "claude-3-5-sonnet-20241022", "Model to use for analysis")
	_ = viper.BindPFlag("model", rootCmd.PersistentFlags().Lookup("model"))

	// Output format
	rootCmd.PersistentFlags().String("output", "pretty", "Output format (pretty, json, markdown)")
	_ = viper.BindPFlag("output_format", rootCmd.PersistentFlags().Lookup("output"))

	// Cache
	rootCmd.PersistentFlags().Bool("no-cache", false, "Disable caching")
	_ = viper.BindPFlag("cache_enabled", rootCmd.PersistentFlags().Lookup("no-cache"))
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Search config in home directory
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		viper.AddConfigPath(home + "/.config/gitwise")
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv() // read in environment variables that match
	viper.SetEnvPrefix("GITWISE")

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		// Config file found and successfully parsed
	}
}
