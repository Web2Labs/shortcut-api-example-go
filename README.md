# Shortcut API Go Example

Welcome to the Shortcut API Go example! This project demonstrates how to build a high-performance, type-safe integration with the Shortcut API using Go.

## 🚀 Features

- **Strongly Typed**: Leverages Go's type system for reliable API interactions.
- **Efficient Uploads**: Streams file uploads using `io.Pipe` (conceptually similar) and `multipart.Writer`.
- **Reusable Client**: Includes a modular `Client` struct that you can drop into your own backend services.

## 📋 Prerequisites

- **Go 1.21+** installed on your machine.
- **API Key**: You need a Web2Labs Shortcut API key.
  - Go to [Web2Labs Shortcut](https://web2labs.com/shortcut)
  - Switch to **API Mode** in the dashboard.
  - Generate your API key.

## 🛠️ Installation

1.  **Clone the repository** (or download these files).

2.  **Set up your API Key**:
    Set it as an environment variable:
    ```bash
    # Linux/macOS
    export SHORTCUT_API_KEY=sk_live_YOUR_KEY

    # Windows (PowerShell)
    $env:SHORTCUT_API_KEY="sk_live_YOUR_KEY"
    ```

## 🏃 Usage

Run the program directly:

```bash
go run main.go path/to/your/video.mp4
```

### What happens next?

1.  **Upload**: The program uploads your video to the Shortcut secure worker cloud.
2.  **Processing**: You'll see a real-time status update in your terminal.
    ```
    Tracking progress for project proj_abc123...
    Status: Editing | Stage: AI processing... | Progress: 60%
    ```
3.  **Results**: Once finished, it prints direct download links for all generated assets.

## 🔌 Library Integration

To use this in your own Go project:

1.  Copy the `Client` struct and methods from `main.go` to your project (e.g., `pkg/shortcut/client.go`).
2.  Import and use it:

```go
client := NewClient("YOUR_API_KEY")

// Upload
config := map[string]interface{}{"shorts": true}
project, err := client.UploadVideo("video.mp4", config)

// Poll
data, err := client.PollStatus(project["projectId"].(string))

// Get Results
results, err := client.GetResults(project["projectId"].(string))
```

## 📚 API Documentation

For complete API reference, including all available configuration options (like generating shorts, subtitles, or using premium cuts), visit our [Official API Docs](https://web2labs.com/docs/api).

## 🤝 Contributing & Support

Found a bug? Have a feature request?
- **Issues**: Please open an issue in this repository.
- **Pull Requests**: PRs are welcome! Please make sure your code follows the existing style.

---
*Built with ❤️ by Web2Labs*
