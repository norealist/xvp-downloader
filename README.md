# XVP Downloader (X Video Picture)

A simple CLI utility written in Go for quickly downloading images and videos from X.com (formerly Twitter) links. The utility leverages the public `api.vxtwitter.com` API to extract media files without requiring user authorization or official API keys.

## Features
- Download pictures/images (`-p` / `--picture`) or videos/GIFs (`-v` / `--video`).
- Download all available media files from a post if no filter is specified.
- Support batch downloading from a text file (`-f` / `--file`).
- Interactive command-line progress bar showing the download status.

## Installation & Compilation
To compile the project, make sure you have Go installed, then run:

```bash
go build -o xvp.exe .
```

## Usage

### 1. Download Pictures
Download only pictures from a tweet:
```bash
xvp.exe --picture https://x.com/username/status/123456789
# or:
xvp.exe -p https://x.com/username/status/123456789
```

### 2. Download Videos
Download only videos or GIFs from a tweet:
```bash
xvp.exe --video https://x.com/username/status/123456789
# or:
xvp.exe -v https://x.com/username/status/123456789
```

### 3. Download All Media
If you run the tool without media type flags, it will download both pictures and videos:
```bash
xvp.exe https://x.com/username/status/123456789
```

### 4. Batch Download from File
You can specify a text file containing tweet links/IDs (either comma-separated or one per line):
```bash
xvp.exe --file links.txt
# or:
xvp.exe -f links.txt
```

If you want to filter batch downloads for only images or only videos, combine the flags:
```bash
# Download only images from the file:
xvp.exe -f links.txt -p

# Download only videos from the file:
xvp.exe -f links.txt -v
```

## Star History

Like this utility? Give it a ⭐ ;D

[![Star History Chart](https://api.star-history.com/chart?repos=norealist/xvp-downloader&type=date&legend=top-left)](https://www.star-history.com/?repos=norealist%2Fxvp-downloader&type=date&legend=top-left)