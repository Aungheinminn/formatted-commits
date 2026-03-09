/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/Aungheinminn/formatted-commits/internal"

	"github.com/Aungheinminn/formatted-commits/internal/gitutils"

	"github.com/Aungheinminn/formatted-commits/internal/openrouter"

	"github.com/Aungheinminn/formatted-commits/internal/config"

	openrouterlib "github.com/revrost/go-openrouter"
)

type OpenrouterRes struct {
	Tasks []string `json:"tasks"`
}

var path string
var hash string
var data OpenrouterRes
var spotApiKey string

// spotCmd represents the spot command
var spotCmd = &cobra.Command{
	Use:   "spot",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {

		path, err := internal.GetFilePath("")

		var openrouterKey string
		if spotApiKey != "" {
			openrouterKey = spotApiKey
		} else {
			openrouterKey = config.GetKeyring()
		}

		if hash == "" {
			fmt.Println("hash is required")
			return
		}

		commit := gitutils.GetCommitByHash(path, hash)
		if err != nil {
			fmt.Println(err)
		}

		response, chatErr := openrouter.ChatCompletion(openrouterKey, []openrouterlib.ChatCompletionMessage{
			openrouterlib.SystemMessage(openrouter.SystemPrompt),
			openrouterlib.UserMessage(commit),
		})
		if chatErr != nil {
			fmt.Println(chatErr)
		}
		unmarshalErr := json.Unmarshal([]byte(response.Choices[0].Message.Content.Text), &data)

		if unmarshalErr != nil {
			fmt.Println(unmarshalErr)
		}

		// fmt.Printf("%+v\n", data)
		for _, task := range data.Tasks {
			fmt.Println(task)
		}

	},
}

func init() {
	rootCmd.AddCommand(spotCmd)

	spotCmd.Flags().StringVarP(&hash, "hash", "c", "", "commit hash")
	spotCmd.Flags().StringVarP(&path, "path", "p", "", "path")
	spotCmd.Flags().StringVarP(&spotApiKey, "api-key", "k", "", "openrouter api-key")
}
