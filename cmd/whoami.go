package cmd

import (
	"fmt"
	"os"

	"github.com/dorkitude/raindrop/pkg/api"
	"github.com/dorkitude/raindrop/pkg/auth"
	"github.com/dorkitude/raindrop/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show authenticated user info",
	Long:  "Display information about the currently authenticated user",
	Run: func(cmd *cobra.Command, args []string) {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		authHeader, err := auth.GetAuthHeader()
		if err != nil {
			output.Error(err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		client := api.NewClient(authHeader)

		resp, err := client.GetUser()
		if err != nil {
			output.Error("Failed to get user info: "+err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		if jsonOut {
			output.JSON(resp.User)
			return
		}

		user := resp.User

		// Display in rich format
		if plaintext {
			fmt.Printf("ID\t%d\n", user.ID)
			fmt.Printf("Email\t%s\n", user.Email)
			fmt.Printf("Name\t%s\n", user.Name)
			fmt.Printf("Full Name\t%s\n", user.FullName)
		} else {
			fmt.Printf("ID:        %d\n", user.ID)
			fmt.Printf("Email:     %s\n", user.Email)
			fmt.Printf("Name:      %s\n", user.Name)
			fmt.Printf("Full Name: %s\n", user.FullName)
		}
	},
}

func init() {
	rootCmd.AddCommand(whoamiCmd)
}
