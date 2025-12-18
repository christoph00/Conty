package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"text/tabwriter"
	"time"

	"github.com/jules/altmount-cli/pkg/config"
	"github.com/spf13/cobra"
)

type QueueItem struct {
	ID        int       `json:"id"`
	NzbPath   string    `json:"nzb_path"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type QueueResponse struct {
	Data []QueueItem `json:"data"`
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "View the status of the download queue",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		if cfg.URL == "" || cfg.APIKey == "" {
			return fmt.Errorf("please run 'altmount-cli init' first")
		}

		status, _ := cmd.Flags().GetString("status")
		url := fmt.Sprintf("%s/api/queue?apikey=%s", cfg.URL, cfg.APIKey)
		if status != "" {
			url = fmt.Sprintf("%s&status=%s", url, status)
		}

		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("server returned non-200 status code: %d", resp.StatusCode)
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response body: %w", err)
		}

		var queueResponse QueueResponse
		if err := json.Unmarshal(body, &queueResponse); err != nil {
			return fmt.Errorf("failed to parse response body: %w", err)
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tSTATUS\tPATH\tCREATED AT\tUPDATED AT")
		for _, item := range queueResponse.Data {
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", item.ID, item.Status, item.NzbPath, item.CreatedAt.Format(time.RFC3339), item.UpdatedAt.Format(time.RFC3339))
		}
		w.Flush()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
	statusCmd.Flags().String("status", "", "Filter by status (pending, processing, completed, failed)")
}
