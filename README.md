# jira-dl

A CLI tool for downloading attachments from Jira issues.

## Installation

```sh
go install github.com/mhillman/jira-dl@latest
```

Or build from source:

```sh
git clone https://github.com/mhillman/jira-dl.git
cd jira-dl
go build -o jira-dl .
```

## Configuration

Set credentials via environment variables:

```sh
export JIRA_URL=https://your-org.atlassian.net
export JIRA_EMAIL=you@example.com
export JIRA_API_TOKEN=your-api-token
```

Or create a config file at `~/.config/jira-dl/config.yaml`:

```yaml
url: https://your-org.atlassian.net
email: you@example.com
api_token: your-api-token
```

## Usage

### List attachments

```sh
jira-dl list PROJ-123
```

```
FILENAME          SIZE      AUTHOR        CREATED
screenshot.png    1.2 MB    Jane Smith    2025-01-15
report.pdf        340 KB    John Doe      2025-01-14
```

### Download attachments

Download all attachments from an issue:

```sh
jira-dl download PROJ-123
```

Download to a specific directory:

```sh
jira-dl download PROJ-123 -o ./attachments
```

Download a specific file by name:

```sh
jira-dl download PROJ-123 --name screenshot.png
```

If a file already exists at the destination, a numeric suffix is added automatically (e.g. `screenshot_1.png`).
