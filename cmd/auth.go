package cmd

import (
	"github.com/dorkitude/raindrop/pkg/auth"
	"github.com/dorkitude/raindrop/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Authentication management",
	Long:  "Manage authentication for Raindrop.io API",
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Login with test token",
	Long:  "Store test token from https://app.raindrop.io/settings/integrations",
	Run: func(cmd *cobra.Command, args []string) {
		token, _ := cmd.Flags().GetString("token")
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		if token == "" {
			output.Error("--token flag is required", plaintext, jsonOut)
			return
		}

		if err := auth.SaveToken(token); err != nil {
			output.Error("Failed to save token: "+err.Error(), plaintext, jsonOut)
			return
		}

		output.Success("Authentication token saved successfully", plaintext, jsonOut)
	},
}

func init() {
	rootCmd.AddCommand(authCmd)
	authCmd.AddCommand(authLoginCmd)

	authLoginCmd.Flags().String("token", "", "Test token from Raindrop.io settings")
	authLoginCmd.MarkFlagRequired("token")
}
