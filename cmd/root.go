package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile   string
	plaintext bool
	jsonOut   bool
)

var rootCmd = &cobra.Command{
	Use:   "raindrop",
	Short: "CLI for Raindrop.io bookmarks",
	Long: `raindrop - CLI tool for consuming Raindrop.io bookmarks.
Primary use case: content inspiration source for AI agents.`,
	Version: "",
}

func Execute(version string) {
	rootCmd.Version = version
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.raindrop.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&plaintext, "plaintext", "p", false, "Output in plain text format")
	rootCmd.PersistentFlags().BoolVarP(&jsonOut, "json", "j", false, "Output in JSON format")

	_ = viper.BindPFlag("plaintext", rootCmd.PersistentFlags().Lookup("plaintext"))
	_ = viper.BindPFlag("json", rootCmd.PersistentFlags().Lookup("json"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".raindrop")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")
		if !plaintext && !jsonOut {
			// Only show config file message in rich output mode
		}
	}
}
