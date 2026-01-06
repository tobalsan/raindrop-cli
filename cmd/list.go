package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/dorkitude/raindrop/pkg/api"
	"github.com/dorkitude/raindrop/pkg/auth"
	"github.com/dorkitude/raindrop/pkg/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List raindrops (bookmarks)",
	Long:  "List raindrops from a collection with optional filtering and sorting",
	Run: func(cmd *cobra.Command, args []string) {
		plaintext := viper.GetBool("plaintext")
		jsonOut := viper.GetBool("json")

		authHeader, err := auth.GetAuthHeader()
		if err != nil {
			output.Error(err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		client := api.NewClient(authHeader)

		collectionID, _ := cmd.Flags().GetInt("collection")
		search, _ := cmd.Flags().GetString("search")
		sort, _ := cmd.Flags().GetString("sort")
		limit, _ := cmd.Flags().GetInt("limit")
		page, _ := cmd.Flags().GetInt("page")

		params := api.ListRaindropsParams{
			CollectionID: collectionID,
			Search:       search,
			Sort:         sort,
			PerPage:      limit,
			Page:         page,
		}

		resp, err := client.ListRaindrops(params)
		if err != nil {
			output.Error("Failed to list raindrops: "+err.Error(), plaintext, jsonOut)
			os.Exit(1)
		}

		if jsonOut {
			output.JSON(resp.Items)
			return
		}

		if len(resp.Items) == 0 {
			output.Info("No raindrops found", plaintext, jsonOut)
			return
		}

		// Build table
		tableData := output.TableData{
			Headers: []string{"ID", "Title", "Domain", "Tags", "Created"},
			Rows:    make([][]string, 0, len(resp.Items)),
		}

		for _, item := range resp.Items {
			tags := strings.Join(item.Tags, ", ")
			if tags == "" {
				tags = "-"
			}

			// Truncate title if too long
			title := item.Title
			if len(title) > 60 {
				title = title[:57] + "..."
			}

			tableData.Rows = append(tableData.Rows, []string{
				fmt.Sprintf("%d", item.ID),
				title,
				item.Domain,
				tags,
				item.Created[:10], // Just the date part
			})
		}

		output.Table(tableData, plaintext, jsonOut)
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().IntP("collection", "c", 0, "Collection ID (0=all, -1=unsorted, -99=trash)")
	listCmd.Flags().StringP("search", "s", "", "Search query")
	listCmd.Flags().String("sort", "-created", "Sort order: -created, created, title, -title, domain, -domain, score")
	listCmd.Flags().IntP("limit", "n", 20, "Results per page (max 50)")
	listCmd.Flags().Int("page", 0, "Page number (0-indexed)")
}
