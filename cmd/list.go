package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/mhillman/jira-dl/internal/jira"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [issue-key]",
	Short: "List attachments on a Jira issue",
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

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "FILENAME\tSIZE\tAUTHOR\tCREATED")
		for _, a := range attachments {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", a.Filename, formatSize(a.Size), a.Author, formatDate(a.Created))
		}
		w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func formatSize(bytes int64) string {
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	switch {
	case bytes >= gb:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
	case bytes >= mb:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(mb))
	case bytes >= kb:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(kb))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func formatDate(isoDate string) string {
	if len(isoDate) >= 10 {
		return isoDate[:10]
	}
	return isoDate
}
