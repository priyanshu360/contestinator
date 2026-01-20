package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage contestinator configuration",
	Long:  `Set or show configuration options for contestinator.`,
}

var username string
var basePath string
var showConfig bool

func init() {
	rootCmd.AddCommand(configCmd)

	configCmd.Flags().StringVar(&username, "username", "", "Codeforces username")
	configCmd.Flags().StringVar(&basePath, "base-path", "", "Base path for storing practice contests")
	configCmd.Flags().BoolVar(&showConfig, "show", false, "Show current configuration")

	configCmd.Run = func(cmd *cobra.Command, args []string) {
		if showConfig {
			showConfigAction()
			return
		}

		if username != "" {
			viper.Set("username", username)
		}
		if basePath != "" {
			viper.Set("base_path", basePath)
		}

		if username != "" || basePath != "" {
			if err := viper.WriteConfig(); err != nil {
				fmt.Fprintln(os.Stderr, "Error writing config:", err)
				os.Exit(1)
			}
			fmt.Println("Configuration saved successfully")
		}
	}
}

func showConfigAction() {
	cfg := viper.AllSettings()
	if len(cfg) == 0 {
		fmt.Println("No configuration found. Use --username and --base-path to set config.")
		return
	}
	fmt.Println("Current configuration:")
	fmt.Printf("  Username:   %s\n", viper.GetString("username"))
	fmt.Printf("  Base Path:  %s\n", viper.GetString("base_path"))
}
