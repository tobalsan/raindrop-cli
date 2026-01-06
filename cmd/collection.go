package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/dorkitude/raindrop/pkg/api"
	"github.com/dorkitude/raindrop/pkg/auth"
	"github.com/dorkitude/raindrop/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var collectionCmd = &cobra.Command{
	Use:   "collection",
	Short: "Manage collections",
	Long:  "List and view Raindrop.io collections",
}

var collectionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List collections",
	Long:  "List all collections or filter by root/children",
	Run: func(cmd *cobra.Command, args []string) {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		authHeader, err := auth.GetAuthHeader()
		if err != nil {
			output.Error(err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		client := api.NewClient(authHeader)

		root, _ := cmd.Flags().GetBool("root")
		children, _ := cmd.Flags().GetBool("children")

		var resp *api.CollectionsResponse

		if children {
			resp, err = client.ListCollections(true)
		} else if root {
			resp, err = client.ListCollections(false)
		} else {
			// Get both root and children
			rootResp, err1 := client.ListCollections(false)
			childResp, err2 := client.ListCollections(true)

			if err1 != nil {
				err = err1
			} else if err2 != nil {
				err = err2
			} else {
				resp = &api.CollectionsResponse{
					Result: true,
					Items:  append(rootResp.Items, childResp.Items...),
				}
			}
		}

		if err != nil {
			output.Error("Failed to list collections: "+err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		if jsonOut {
			output.JSON(resp.Items)
			return
		}

		if len(resp.Items) == 0 {
			output.Info("No collections found", plaintext, jsonOut)
			return
		}

		// Build table
		tableData := output.TableData{
			Headers: []string{"ID", "Title", "Count", "Parent", "Created"},
			Rows:    make([][]string, 0, len(resp.Items)),
		}

		for _, item := range resp.Items {
			parent := "-"
			if item.Parent != nil {
				parent = fmt.Sprintf("%d", item.Parent.ID)
			}

			// Truncate title if too long
			title := item.Title
			if len(title) > 40 {
				title = title[:37] + "..."
			}

			tableData.Rows = append(tableData.Rows, []string{
				fmt.Sprintf("%d", item.ID),
				title,
				fmt.Sprintf("%d", item.Count),
				parent,
				item.Created[:10], // Just the date part
			})
		}

		output.Table(tableData, plaintext, jsonOut)
	},
}

var collectionGetCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a single collection by ID",
	Long:  "Retrieve detailed information about a specific collection",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		id, err := strconv.Atoi(args[0])
		if err != nil {
			output.Error("Invalid collection ID: "+args[0], plaintext, jsonOut)
			os.Exit(1)
		}

		authHeader, err := auth.GetAuthHeader()
		if err != nil {
			output.Error(err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		client := api.NewClient(authHeader)

		resp, err := client.GetCollection(id)
		if err != nil {
			output.Error("Failed to get collection: "+err.Error(), plaintext, jsonOut)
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
			fmt.Printf("Count\t%d\n", item.Count)
			if item.Parent != nil {
				fmt.Printf("Parent\t%d\n", item.Parent.ID)
			} else {
				fmt.Printf("Parent\t-\n")
			}
			fmt.Printf("Created\t%s\n", item.Created)
		} else {
			fmt.Printf("ID:      %d\n", item.ID)
			fmt.Printf("Title:   %s\n", item.Title)
			fmt.Printf("Count:   %d\n", item.Count)
			if item.Parent != nil {
				fmt.Printf("Parent:  %d\n", item.Parent.ID)
			} else {
				fmt.Printf("Parent:  -\n")
			}
			fmt.Printf("Created: %s\n", item.Created)
		}
	},
}

func init() {
	rootCmd.AddCommand(collectionCmd)
	collectionCmd.AddCommand(collectionListCmd)
	collectionCmd.AddCommand(collectionGetCmd)

	collectionListCmd.Flags().Bool("root", false, "Only root collections")
	collectionListCmd.Flags().Bool("children", false, "Only nested collections")
}
