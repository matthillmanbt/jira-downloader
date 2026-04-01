package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "jira-dl",
	Short: "Download attachments from Jira issues",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)
}

func initConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("$HOME/.config/jira-dl")

	viper.SetEnvPrefix("")
	viper.BindEnv("url", "JIRA_URL")
	viper.BindEnv("email", "JIRA_EMAIL")
	viper.BindEnv("api_token", "JIRA_API_TOKEN")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintf(os.Stderr, "Error reading config: %v\n", err)
			os.Exit(1)
		}
	}
}

// validateConfig checks that all required config values are present and returns them.
func validateConfig() (url, email, token string) {
	url = viper.GetString("url")
	email = viper.GetString("email")
	token = viper.GetString("api_token")

	missing := []string{}
	if url == "" {
		missing = append(missing, "url (set JIRA_URL or url in config file)")
	}
	if email == "" {
		missing = append(missing, "email (set JIRA_EMAIL or email in config file)")
	}
	if token == "" {
		missing = append(missing, "api_token (set JIRA_API_TOKEN or api_token in config file)")
	}

	if len(missing) > 0 {
		fmt.Fprintln(os.Stderr, "Missing required configuration:")
		for _, m := range missing {
			fmt.Fprintf(os.Stderr, "  - %s\n", m)
		}
		os.Exit(1)
	}
	return
}
