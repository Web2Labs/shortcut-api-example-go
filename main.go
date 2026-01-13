package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Client handles communication with the Studio API
type Client struct {
	APIKey  string
	BaseURL string
	HTTP    *http.Client
}

// NewClient creates a new Studio API client
func NewClient(apiKey string) *Client {
	baseURL := os.Getenv("STUDIO_API_URL")
	if baseURL == "" {
		baseURL = os.Getenv("SHORTCUT_API_URL")
	}
	if baseURL == "" {
		baseURL = "https://web2labs.com"
	}
	return &Client{
		APIKey:  apiKey,
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// UploadVideo uploads a video file to the API
func (c *Client) UploadVideo(filePath string, config map[string]interface{}) (map[string]interface{}, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}
	_, err = io.Copy(part, file)
	if err != nil {
		return nil, fmt.Errorf("failed to copy file content: %w", err)
	}

	if config != nil {
		configBytes, _ := json.Marshal(config)
		_ = writer.WriteField("configuration", string(configBytes))
	}

	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	req, err := http.NewRequest("POST", c.BaseURL+"/api/v1/projects/upload", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-API-Key", c.APIKey)

	fmt.Printf("Uploading %s...\n", filePath)
	return c.doRequest(req)
}

// PollStatus checks the status of a project until it completes or fails
func (c *Client) PollStatus(projectID string) (map[string]interface{}, error) {
	fmt.Printf("Tracking progress for project %s...\n", projectID)

	for {
		req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/projects/%s/status", c.BaseURL, projectID), nil)
		req.Header.Set("X-API-Key", c.APIKey)

		data, err := c.doRequest(req)
		if err != nil {
			// Handle transient errors by retrying
			time.Sleep(5 * time.Second)
			continue
		}

		status := data["status"].(string)
		normalized := strings.ToLower(status)
		progress := data["progress"].(map[string]interface{})
		percentage := progress["percentage"].(float64)
		stage := progress["stage"].(string)

		fmt.Printf("\rStatus: %s | Stage: %s | Progress: %.0f%%", status, stage, percentage)

		if normalized == "completed" {
			fmt.Println("\nProcessing completed successfully!")
			return data, nil
		} else if normalized == "failed" {
			fmt.Println()
			errorInfo := data["error"].(map[string]interface{})
			return nil, fmt.Errorf("processing failed: %v", errorInfo["message"])
		}

		time.Sleep(5 * time.Second)
	}
}

// GetResults retrieves the download URLs for a completed project
func (c *Client) GetResults(projectID string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", fmt.Sprintf("%s/api/v1/projects/%s/results", c.BaseURL, projectID), nil)
	req.Header.Set("X-API-Key", c.APIKey)

	return c.doRequest(req)
}

func (c *Client) doRequest(req *http.Request) (map[string]interface{}, error) {
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error: %s", string(bodyBytes))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		return nil, err
	}

	return result["data"].(map[string]interface{}), nil
}

func main() {
	apiKey := os.Getenv("STUDIO_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("SHORTCUT_API_KEY")
	}
	if apiKey == "" {
		fmt.Println("Error: STUDIO_API_KEY environment variable not set.")
		os.Exit(1)
	}

	videoPath := "example_video.mp4"
	if len(os.Args) > 1 {
		videoPath = os.Args[1]
	}

	if _, err := os.Stat(videoPath); os.IsNotExist(err) {
		fmt.Printf("Error: File not found at %s\n", videoPath)
		fmt.Println("Usage: go run main.go <path_to_video_file>")
		os.Exit(1)
	}

	client := NewClient(apiKey)

	// 1. Upload
	config := map[string]interface{}{
		"shorts":   true,
		"subtitle": true,
	}
	project, err := client.UploadVideo(videoPath, config)
	if err != nil {
		fmt.Printf("Upload failed: %v\n", err)
		os.Exit(1)
	}

	projectID := project["projectId"].(string)
	fmt.Printf("Project created: %s\n", projectID)

	// 2. Poll
	_, err = client.PollStatus(projectID)
	if err != nil {
		fmt.Printf("Polling failed: %v\n", err)
		os.Exit(1)
	}

	// 3. Get Results
	results, err := client.GetResults(projectID)
	if err != nil {
		fmt.Printf("Failed to get results: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n" + "==================================================")
	fmt.Println("RESULTS")
	fmt.Println("==================================================")

	if mainVideo, ok := results["mainVideo"].(map[string]interface{}); ok {
		fmt.Printf("\nMain Video: %s\n", mainVideo["url"])
	}

	if shorts, ok := results["shorts"].([]interface{}); ok {
		fmt.Printf("\nShorts (%d generated):\n", len(shorts))
		for _, s := range shorts {
			short := s.(map[string]interface{})
			fmt.Printf("- %s: %s\n", short["filename"], short["url"])
		}
	}

	if subtitles, ok := results["subtitles"].(map[string]interface{}); ok {
		fmt.Printf("\nSubtitles: %s\n", subtitles["url"])
	}

	// Thumbnails (download)
	if thumbs, ok := results["thumbnails"].([]interface{}); ok && len(thumbs) > 0 {
		fmt.Printf("\nThumbnails (%d):\n", len(thumbs))
		baseName := strings.TrimSuffix(filepath.Base(videoPath), filepath.Ext(videoPath))
		for _, tt := range thumbs {
			t, _ := tt.(map[string]interface{})
			if t == nil {
				continue
			}
			imageUrl, _ := t["imageUrl"].(string)
			if imageUrl == "" {
				continue
			}
			variant, _ := t["variant"].(string)
			if variant == "" {
				variant = "A"
			}
			ext, _ := t["imageExt"].(string)
			if ext == "" {
				ext = "png"
			}

			url := imageUrl
			if !strings.HasPrefix(url, "http") {
				url = client.BaseURL + url
			}

			req, _ := http.NewRequest("GET", url, nil)
			req.Header.Set("X-API-Key", client.APIKey)
			resp, err := client.HTTP.Do(req)
			if err != nil {
				fmt.Printf("- %s: download failed: %v\n", variant, err)
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode >= 400 {
				fmt.Printf("- %s: download failed: %s\n", variant, string(body))
				continue
			}

			outPath := fmt.Sprintf("%s_thumbnail_%s.%s", baseName, variant, ext)
			if err := os.WriteFile(outPath, body, 0644); err != nil {
				fmt.Printf("- %s: failed to write file: %v\n", variant, err)
				continue
			}
			fmt.Printf("- %s: saved to %s\n", variant, outPath)
		}
	}

	fmt.Println("\n" + "==================================================")
}
