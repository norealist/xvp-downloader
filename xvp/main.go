package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	var pictureMode bool
	var videoMode bool
	var fileInput string
	var urls []string
	quality := "orig"

	// Manual argument parsing to support flexible flags:
	// e.g. -p URL, --picture URL, -f list.txt, -f list.txt -p
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		switch arg {
		case "-h", "--help", "-help":
			printUsage()
			return
		case "-p", "--picture":
			pictureMode = true
			// If the next argument exists and is a URL/ID (doesn't start with -)
			if i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "-") {
				urls = append(urls, os.Args[i+1])
				i++
			}
		case "-v", "--video":
			videoMode = true
			// If the next argument exists and is a URL/ID (doesn't start with -)
			if i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "-") {
				urls = append(urls, os.Args[i+1])
				i++
			}
		case "-f", "--file":
			if i+1 < len(os.Args) {
				fileInput = os.Args[i+1]
				i++
			} else {
				fmt.Fprintln(os.Stderr, "Error: --file/-f requires a file path argument.")
				printUsage()
				os.Exit(1)
			}
		case "-q", "--quality":
			if i+1 < len(os.Args) {
				quality = os.Args[i+1]
				i++
			} else {
				fmt.Fprintln(os.Stderr, "Error: --quality/-q requires a quality level (low, medium, high, orig).")
				printUsage()
				os.Exit(1)
			}
		default:
			// Treat as positional URL or ID argument
			if !strings.HasPrefix(arg, "-") {
				urls = append(urls, arg)
			} else {
				fmt.Fprintf(os.Stderr, "Error: Unknown flag '%s'\n", arg)
				printUsage()
				os.Exit(1)
			}
		}
	}

	// Validate that we have at least some input
	if len(urls) == 0 && fileInput == "" {
		fmt.Fprintln(os.Stderr, "Error: No URL, Tweet ID, or input file provided.")
		printUsage()
		os.Exit(1)
	}

	// Resolve the media filter
	filter := FilterAll
	if pictureMode && !videoMode {
		filter = FilterPicture
		fmt.Println("Filter enabled: Downloading pictures/images only.")
	} else if videoMode && !pictureMode {
		filter = FilterVideo
		fmt.Println("Filter enabled: Downloading videos/GIFs only.")
	} else if pictureMode && videoMode {
		fmt.Println("Both picture and video filters selected. Downloading all media.")
	}

	// Mode 1: Batch download from file
	if fileInput != "" {
		fmt.Printf("Reading URLs from file: %s...\n", fileInput)
		fileUrls, err := parseLinksFromFile(fileInput)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing file: %v\n", err)
			os.Exit(1)
		}

		if len(fileUrls) == 0 {
			fmt.Println("No valid links found in the text file.")
			return
		}

		fmt.Printf("Found %d link(s) to process.\n", len(fileUrls))
		for idx, link := range fileUrls {
			fmt.Printf("\n[%d/%d] Processing %s\n", idx+1, len(fileUrls), link)
			if err := processTweet(link, filter, quality); err != nil {
				fmt.Fprintf(os.Stderr, "  Error: %v\n", err)
			}
		}
		fmt.Println("\nBatch download complete.")
		return
	}

	// Mode 2: Single or multiple URLs directly from CLI arguments
	for idx, urlVal := range urls {
		if len(urls) > 1 {
			fmt.Printf("\n[%d/%d] Processing %s\n", idx+1, len(urls), urlVal)
		}
		if err := processTweet(urlVal, filter, quality); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			if len(urls) == 1 {
				os.Exit(1)
			}
		}
	}
}

func printUsage() {
	fmt.Println(`XVP Downloader (X Video Picture)
A CLI tool to download images and videos from X.com (Twitter) posts.

Usage:
  xvp.exe [options] <URL/TweetID>
  xvp.exe -f <path_to_txt> [options]

Options:
  -p, --picture         Download pictures/images (can take URL directly, e.g. -p URL)
  -v, --video           Download videos/GIFs (can take URL directly, e.g. -v URL)
  -f, --file <path>     Read links/IDs from a text file (comma-separated or one per line)
  -q, --quality <val>   Specify image quality: low, medium, high, orig (default: orig)
  -h, --help            Show this help message

Examples:
  xvp.exe -p https://x.com/username/status/123456789
  xvp.exe -v https://x.com/username/status/123456789
  xvp.exe https://x.com/username/status/123456789 (downloads all media)
  xvp.exe -f links.txt -q medium -p (downloads only medium quality images from list)`)
}
