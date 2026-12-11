# MarkBrowse

[![Image from Gyazo](https://i.gyazo.com/ca8f00eea4b042a10ca1d099a60f2867.png)](https://gyazo.com/ca8f00eea4b042a10ca1d099a60f2867)

A simple CLI tool to browse Markdown files via a web interface.

## Installation

```bash
go build
```

## Usage

```bash
markbrowse [--port <port>] <directory>
```

Example:
```bash
markbrowse ./
markbrowse --port 3000 ./docs
```

## Features

- Browse Markdown files in a directory structure
- Server-side rendered file list in sidebar
- Client-side Markdown rendering with marked.js
- Mermaid diagram support
- Automatic index.md/README.md detection for directories
- Hides files and directories matching the root `.gitignore` from the sidebar
- Lists uncommitted Markdown files in the sidebar when the directory is in a git repository
- Lists Markdown files added or modified on the current branch when it is not the default branch
- Single binary distribution with embedded assets

## Test

This is a test markdown file with various elements:

### Code Block

```go
func main() {
    fmt.Println("Hello, World!")
}
```

### List

- Item 1
- Item 2
  - Nested item
- Item 3

### Table

| Column 1 | Column 2 |
|----------|----------|
| Value 1  | Value 2  |
| Value 3  | Value 4  |

### Mermaid Diagram

```mermaid
graph TD
    A[Start] --> B{Is it working?}
    B -->|Yes| C[Great!]
    B -->|No| D[Debug]
    D --> A
```
