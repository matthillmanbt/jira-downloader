package jira

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Attachment struct {
	ID       string
	Filename string
	Size     int64
	Author   string
	Created  string
	Content  string
}

type Client struct {
	baseURL    string
	email      string
	apiToken   string
	httpClient *http.Client
}

func NewClient(baseURL, email, apiToken string) *Client {
	return &Client{
		baseURL:    baseURL,
		email:      email,
		apiToken:   apiToken,
		httpClient: &http.Client{},
	}
}

type issueResponse struct {
	Fields struct {
		Attachment []attachmentJSON `json:"attachment"`
	} `json:"fields"`
}

type attachmentJSON struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Author   struct {
		DisplayName string `json:"displayName"`
	} `json:"author"`
	Created string `json:"created"`
	Content string `json:"content"`
}

func (c *Client) GetIssueAttachments(issueKey string) ([]Attachment, error) {
	url := fmt.Sprintf("%s/rest/api/3/issue/%s?fields=attachment", c.baseURL, issueKey)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(c.email, c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// continue
	case http.StatusNotFound:
		return nil, fmt.Errorf("issue %s not found", issueKey)
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, fmt.Errorf("authentication failed -- check your credentials")
	default:
		return nil, fmt.Errorf("unexpected status %d from Jira API", resp.StatusCode)
	}

	var issue issueResponse
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	attachments := make([]Attachment, len(issue.Fields.Attachment))
	for i, a := range issue.Fields.Attachment {
		attachments[i] = Attachment{
			ID:       a.ID,
			Filename: a.Filename,
			Size:     a.Size,
			Author:   a.Author.DisplayName,
			Created:  a.Created,
			Content:  a.Content,
		}
	}
	return attachments, nil
}

func (c *Client) DownloadAttachment(attachment Attachment, destPath string) error {
	req, err := http.NewRequest("GET", attachment.Content, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.SetBasicAuth(c.email, c.apiToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("downloading %s: %w", attachment.Filename, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading %s: unexpected status %d", attachment.Filename, resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("creating file %s: %w", destPath, err)
	}

	if _, err := io.Copy(f, resp.Body); err != nil {
		f.Close()
		os.Remove(destPath)
		return fmt.Errorf("writing %s: %w", attachment.Filename, err)
	}
	return f.Close()
}
