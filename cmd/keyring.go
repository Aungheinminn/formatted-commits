/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/Aungheinminn/formatted-commits/internal/config"
)

var apiKey string

// keyringCmd represents the keyring command
var keyringCmd = &cobra.Command{
	Use:   "keyring",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Provide your Openrouter api-key:")
		_, err := fmt.Scanln(&apiKey)

		if err != nil {
			fmt.Println(err)
		}

		config.SetKeyring(apiKey)
	},
}

func init() {
	rootCmd.AddCommand(keyringCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// keyringCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// keyringCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
