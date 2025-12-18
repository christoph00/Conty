package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jules/altmount-cli/pkg/config"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [file_path]",
	Short: "Add a new NZB file to the download queue",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if cfg.URL == "" || cfg.APIKey == "" {
			return fmt.Errorf("please run 'altmount-cli init' first")
		}

		filePath := args[0]
		relativePath, _ := cmd.Flags().GetString("relative-path")

		requestBody, err := json.Marshal(map[string]string{
			"file_path":     filePath,
			"relative_path": relativePath,
		})
		if err != nil {
			return fmt.Errorf("failed to create request body: %w", err)
		}

		url := fmt.Sprintf("%s/api/import/file?apikey=%s", cfg.URL, cfg.APIKey)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
		if err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("server returned non-200 status code: %d", resp.StatusCode)
		}

		fmt.Println("File successfully added to the import queue.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().String("relative-path", "", "Path to strip from the file destination")
}
