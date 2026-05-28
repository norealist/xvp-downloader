package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// VxTweet represents the JSON response from api.vxtwitter.com
type VxTweet struct {
	TweetID       string            `json:"tweetID"`
	MediaURLs     []string          `json:"mediaURLs"`
	MediaExtended []VxMediaExtended `json:"media_extended"`
	Text          string            `json:"text"`
	UserScreenName string           `json:"user_screen_name"`
}

// VxMediaExtended represents detailed media info inside VxTweet
type VxMediaExtended struct {
	URL  string `json:"url"`
	Type string `json:"type"` // "image", "video", "gif"
}

// MediaFilter restricts downloaded media type
type MediaFilter string

const (
	FilterAll     MediaFilter = "all"
	FilterPicture MediaFilter = "picture"
	FilterVideo   MediaFilter = "video"
)

var tweetURLRegex = regexp.MustCompile(`https?://(?:www\.|mobile\.)?(?:twitter|x)\.com/([^/]+)/status/(\d+)`)
var tweetIDRegex = regexp.MustCompile(`^\d+$`)

// parseTweetInfo extracts username and tweet ID from URL or numeric string
func parseTweetInfo(input string) (string, string, error) {
	input = strings.TrimSpace(input)
	if tweetIDRegex.MatchString(input) {
		return "i", input, nil
	}

	matches := tweetURLRegex.FindStringSubmatch(input)
	if len(matches) == 3 {
		return matches[1], matches[2], nil
	}

	return "", "", fmt.Errorf("invalid Twitter/X URL or Tweet ID: %s", input)
}

// fetchTweetMetadata calls the public vxTwitter API to fetch tweet details
func fetchTweetMetadata(username, tweetID string) (*VxTweet, error) {
	apiURL := fmt.Sprintf("https://api.vxtwitter.com/%s/status/%s", username, tweetID)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to vxTwitter: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("tweet %s not found (or account is private)", tweetID)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status code %d", resp.StatusCode)
	}

	var tweet VxTweet
	if err := json.NewDecoder(resp.Body).Decode(&tweet); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &tweet, nil
}

// getMediaExtension gets the file extension from the URL path or query parameter
func getMediaExtension(mediaURL string) string {
	u, err := url.Parse(mediaURL)
	if err != nil {
		return "bin"
	}
	if format := u.Query().Get("format"); format != "" {
		return format
	}
	path := u.Path
	ext := filepath.Ext(path)
	if ext != "" {
		return strings.TrimPrefix(ext, ".")
	}
	return "bin"
}

// getImageURLWithQuality rewrites a Twitter image URL to target the specified quality level
func getImageURLWithQuality(mediaURL string, quality string) string {
	u, err := url.Parse(mediaURL)
	if err != nil {
		return mediaURL
	}

	// Only modify twimg media URLs
	if u.Host != "pbs.twimg.com" || !strings.Contains(u.Path, "/media/") {
		return mediaURL
	}

	// Normalize quality value
	qVal := "orig" // default
	switch strings.ToLower(quality) {
	case "low", "small":
		qVal = "small"
	case "medium":
		qVal = "medium"
	case "high", "large":
		qVal = "large"
	case "thumb":
		qVal = "thumb"
	case "orig", "original", "":
		qVal = "orig"
	default:
		qVal = quality
	}

	q := u.Query()
	if q.Get("format") != "" {
		q.Set("name", qVal)
		u.RawQuery = q.Encode()
		return u.String()
	}

	// For legacy URLs or direct filenames (e.g. /media/file.jpg)
	pathParts := strings.Split(u.Path, "/")
	if len(pathParts) > 0 {
		filename := pathParts[len(pathParts)-1]
		dotIdx := strings.LastIndex(filename, ".")
		if dotIdx != -1 {
			baseName := filename[:dotIdx]
			ext := filename[dotIdx+1:]
			pathParts[len(pathParts)-1] = baseName
			u.Path = strings.Join(pathParts, "/")

			q.Set("format", ext)
			q.Set("name", qVal)
			u.RawQuery = q.Encode()
			return u.String()
		}
	}

	return mediaURL
}

// ProgressWriter tracks bytes written and draws a progress bar
type ProgressWriter struct {
	Total      int64
	Downloaded int64
	Filename   string
	Writer     io.Writer
}

func (pw *ProgressWriter) Write(p []byte) (int, error) {
	n, err := pw.Writer.Write(p)
	pw.Downloaded += int64(n)
	pw.drawProgressBar()
	return n, err
}

func (pw *ProgressWriter) drawProgressBar() {
	const barWidth = 30
	var percentage float64
	if pw.Total > 0 {
		percentage = float64(pw.Downloaded) / float64(pw.Total) * 100
	}

	filledWidth := int(float64(barWidth) * (percentage / 100))
	if filledWidth > barWidth {
		filledWidth = barWidth
	}

	bar := make([]rune, barWidth)
	for i := 0; i < barWidth; i++ {
		if i < filledWidth {
			bar[i] = '█'
		} else {
			bar[i] = '░'
		}
	}

	downloadedStr := formatSize(pw.Downloaded)
	totalStr := "unknown"
	if pw.Total > 0 {
		totalStr = formatSize(pw.Total)
	}

	// Using carriage return \r to overwrite line
	fmt.Printf("\rDownloading %-20s [%s] %3.0f%% (%s / %s)  ", 
		truncateString(pw.Filename, 20),
		string(bar), 
		percentage, 
		downloadedStr, 
		totalStr,
	)
}

func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// downloadFile downloads a single URL to the target path, showing progress
func downloadFile(urlStr, destPath string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(urlStr)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download request failed with status: %s", resp.Status)
	}

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer out.Close()

	pw := &ProgressWriter{
		Total:    resp.ContentLength,
		Filename: filepath.Base(destPath),
		Writer:   out,
	}

	_, err = io.Copy(pw, resp.Body)
	fmt.Println() // Print newline to finalize progress bar
	return err
}

// parseLinksFromFile reads a file and splits content by commas or newlines
func parseLinksFromFile(path string) ([]string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	rawText := string(content)
	// Replace commas and CRLF with simple newlines
	rawText = strings.ReplaceAll(rawText, ",", "\n")
	rawText = strings.ReplaceAll(rawText, "\r\n", "\n")

	lines := strings.Split(rawText, "\n")
	var links []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		links = append(links, trimmed)
	}
	return links, nil
}

// processTweet fetches and downloads matching media from a single tweet
func processTweet(tweetInput string, filter MediaFilter, quality string) error {
	username, tweetID, err := parseTweetInfo(tweetInput)
	if err != nil {
		return err
	}

	fmt.Printf("Fetching details for tweet %s...\n", tweetID)
	tweet, err := fetchTweetMetadata(username, tweetID)
	if err != nil {
		return err
	}

	var mediaToDownload []VxMediaExtended

	// If media_extended is empty, fall back to mediaURLs
	if len(tweet.MediaExtended) == 0 {
		for _, mURL := range tweet.MediaURLs {
			// Infer type based on extension
			ext := getMediaExtension(mURL)
			mediaType := "image"
			if ext == "mp4" || ext == "m3u8" || ext == "webm" {
				mediaType = "video"
			} else if ext == "gif" {
				mediaType = "gif"
			}
			mediaToDownload = append(mediaToDownload, VxMediaExtended{
				URL:  mURL,
				Type: mediaType,
			})
		}
	} else {
		mediaToDownload = tweet.MediaExtended
	}

	downloadCount := 0
	for i, media := range mediaToDownload {
		matchesFilter := false
		switch filter {
		case FilterPicture:
			if media.Type == "image" {
				matchesFilter = true
			}
		case FilterVideo:
			if media.Type == "video" || media.Type == "gif" {
				matchesFilter = true
			}
		case FilterAll:
			matchesFilter = true
		}

		if !matchesFilter {
			continue
		}

		downloadURL := media.URL
		if media.Type == "image" {
			downloadURL = getImageURLWithQuality(media.URL, quality)
		}

		ext := getMediaExtension(downloadURL)
		filename := fmt.Sprintf("xvp_%s_%d.%s", tweet.TweetID, i+1, ext)
		fmt.Printf("↳ [%s] %s\n", media.Type, downloadURL)

		err := downloadFile(downloadURL, filename)
		if err != nil {
			fmt.Printf("  ERROR downloading %s: %v\n", filename, err)
		} else {
			downloadCount++
		}
	}

	if downloadCount == 0 {
		fmt.Println("No media files matched your filter in this tweet.")
	} else {
		fmt.Printf("Successfully downloaded %d media file(s).\n", downloadCount)
	}

	return nil
}
