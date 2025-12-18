package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/jules/altmount-cli/pkg/config"
	"github.com/spf13/cobra"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	APIKey string `json:"api_key"`
}

type AuthResponse struct {
	Data struct {
		User UserResponse `json:"user"`
	} `json:"data"`
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the altmount-cli",
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Enter AltMount URL: ")
		url, _ := reader.ReadString('\n')
		url = strings.TrimSpace(url)

		// Try to create initial user
		fmt.Print("Enter username for initial admin user: ")
		username, _ := reader.ReadString('\n')
		username = strings.TrimSpace(username)

		fmt.Print("Enter email for initial admin user: ")
		email, _ := reader.ReadString('\n')
		email = strings.TrimSpace(email)

		fmt.Print("Enter password for initial admin user: ")
		password, _ := reader.ReadString('\n')
		password = strings.TrimSpace(password)

		registerReq := RegisterRequest{
			Username: username,
			Email:    email,
			Password: password,
		}

		reqBody, err := json.Marshal(registerReq)
		if err != nil {
			return fmt.Errorf("failed to create request body: %w", err)
		}

		registerURL := fmt.Sprintf("%s/api/auth/register", url)
		resp, err := http.Post(registerURL, "application/json", bytes.NewBuffer(reqBody))
		if err != nil {
			return fmt.Errorf("failed to send request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				return fmt.Errorf("failed to read response body: %w", err)
			}

			var authResponse AuthResponse
			if err := json.Unmarshal(body, &authResponse); err != nil {
				return fmt.Errorf("failed to parse response body: %w", err)
			}

			cfg := &config.Config{
				URL:    url,
				APIKey: authResponse.Data.User.APIKey,
			}

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Println("Initial admin user created and configuration saved successfully.")
			return nil
		}

		if resp.StatusCode == http.StatusConflict {
			fmt.Println("An admin user already exists.")
			fmt.Print("Please enter your API Key: ")
			apiKey, _ := reader.ReadString('\n')
			apiKey = strings.TrimSpace(apiKey)

			cfg := &config.Config{
				URL:    url,
				APIKey: apiKey,
			}

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}

			fmt.Println("Configuration saved successfully.")
			return nil
		}

		return fmt.Errorf("failed to initialize, server returned non-200 status code: %d", resp.StatusCode)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
