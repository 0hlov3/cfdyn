/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"context"
	"fmt"

	"github.com/0hlov3/cfdyn/internal/ipdetect"
	"github.com/0hlov3/cfdyn/internal/models"
	"github.com/spf13/cobra"
)

// getmyipCmd represents the getmyip command
var getmyipCmd = &cobra.Command{
	Use:   "getmyip",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("getmyip called")
		ctx := context.Background()

		// Default (Cloudflare trace)
		ip1, err := ipdetect.GetPublicIP(ctx, models.IPConfig{Source: models.SourceCloudflare})
		if err != nil {
			panic(err)
		}
		fmt.Println("Cloudflare IP:", ip1)

		// ipify (JSON)
		ip2, err := ipdetect.GetPublicIP(ctx, models.IPConfig{Source: models.SourceIPify})
		if err != nil {
			panic(err)
		}
		fmt.Println("ipify IP:", ip2)

		// Custom endpoint (e.g., raw text IP)
		ip3, err := ipdetect.GetPublicIP(ctx, models.IPConfig{
			Source:           models.SourceCustom,
			EndpointOverride: "https://ifconfig.co/ip",
		})
		if err != nil {
			panic(err)
		}
		fmt.Println("Custom IP:", ip3)
	},
}

func init() {
	rootCmd.AddCommand(getmyipCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// getmyipCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// getmyipCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
