package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/dorkitude/raindrop/pkg/api"
	"github.com/dorkitude/raindrop/pkg/auth"
	"github.com/dorkitude/raindrop/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var getCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a single raindrop by ID",
	Long:  "Retrieve detailed information about a specific raindrop",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		id, err := strconv.Atoi(args[0])
		if err != nil {
			output.Error("Invalid raindrop ID: "+args[0], plaintext, jsonOut)
			os.Exit(1)
		}

		authHeader, err := auth.GetAuthHeader()
		if err != nil {
			output.Error(err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		client := api.NewClient(authHeader)

		resp, err := client.GetRaindrop(id)
		if err != nil {
			output.Error("Failed to get raindrop: "+err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		if jsonOut {
			output.JSON(resp.Item)
			return
		}

		item := resp.Item

		// Display in rich format
		if plaintext {
			fmt.Printf("ID\t%d\n", item.ID)
			fmt.Printf("Title\t%s\n", item.Title)
			fmt.Printf("Link\t%s\n", item.Link)
			fmt.Printf("Domain\t%s\n", item.Domain)
			fmt.Printf("Type\t%s\n", item.Type)
			fmt.Printf("Tags\t%s\n", strings.Join(item.Tags, ", "))
			fmt.Printf("Excerpt\t%s\n", item.Excerpt)
			fmt.Printf("Created\t%s\n", item.Created)
			fmt.Printf("Collection\t%d\n", item.Collection.ID)
		} else {
			fmt.Printf("ID:         %d\n", item.ID)
			fmt.Printf("Title:      %s\n", item.Title)
			fmt.Printf("Link:       %s\n", item.Link)
			fmt.Printf("Domain:     %s\n", item.Domain)
			fmt.Printf("Type:       %s\n", item.Type)
			fmt.Printf("Tags:       %s\n", strings.Join(item.Tags, ", "))
			fmt.Printf("Excerpt:    %s\n", item.Excerpt)
			fmt.Printf("Created:    %s\n", item.Created)
			fmt.Printf("Collection: %d\n", item.Collection.ID)
		}
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
