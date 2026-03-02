/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Aungheinminn/formatted-commits/internal"

	"github.com/Aungheinminn/formatted-commits/internal/gitutils"
)

var path string
var hash string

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

		if hash == "" {
			fmt.Println("hash is required")
			return
		}

		commit := gitutils.GetCommitByHash(path, hash)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(path, commit)
	},
}

func init() {
	rootCmd.AddCommand(spotCmd)

	spotCmd.Flags().StringVarP(&hash, "hash", "c", "", "commit hash")
	spotCmd.Flags().StringVarP(&path, "path", "p", "", "path")
}
