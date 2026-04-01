package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mhillman/jira-dl/internal/jira"
	"github.com/spf13/cobra"
)

var (
	outputDir      string
	attachmentName string
)

var downloadCmd = &cobra.Command{
	Use:   "download [issue-key]",
	Short: "Download attachments from a Jira issue",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		issueKey := args[0]
		url, email, token := validateConfig()

		client := jira.NewClient(url, email, token)
		attachments, err := client.GetIssueAttachments(issueKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if len(attachments) == 0 {
			fmt.Printf("No attachments on %s\n", issueKey)
			return
		}

		// Filter by name if specified
		if attachmentName != "" {
			filtered := []jira.Attachment{}
			for _, a := range attachments {
				if a.Filename == attachmentName {
					filtered = append(filtered, a)
				}
			}
			if len(filtered) == 0 {
				fmt.Fprintf(os.Stderr, "Error: attachment %q not found on %s\n", attachmentName, issueKey)
				os.Exit(1)
			}
			attachments = filtered
		}

		// Create output directory if needed
		if err := os.MkdirAll(outputDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
			os.Exit(1)
		}

		hadError := false
		for _, a := range attachments {
			destPath := uniquePath(filepath.Join(outputDir, a.Filename))
			fmt.Printf("Downloading %s (%s)...\n", a.Filename, formatSize(a.Size))

			if err := client.DownloadAttachment(a, destPath); err != nil {
				fmt.Fprintf(os.Stderr, "  Failed: %v\n", err)
				hadError = true
				continue
			}
			fmt.Printf("  Saved to %s\n", destPath)
		}

		if hadError {
			os.Exit(1)
		}
	},
}

func init() {
	downloadCmd.Flags().StringVarP(&outputDir, "output-dir", "o", ".", "destination directory for downloads")
	downloadCmd.Flags().StringVar(&attachmentName, "name", "", "download only the attachment with this filename")
	rootCmd.AddCommand(downloadCmd)
}

func uniquePath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}

	dir := filepath.Dir(path)
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(filepath.Base(path), ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s_%d%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}
