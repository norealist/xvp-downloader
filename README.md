# XVP Downloader (X Video Picture)

A simple Go-based CLI utility to quickly download images and videos from X.com (Twitter) links. The utility uses the public `api.vxtwitter.com` API to extract media files without requiring authentication or official API keys.

## Features
- Download pictures/images (`-p` / `--picture`) or videos/GIFs (`-v` / `--video`).
- Download all available media files from a post if no filter is specified.
- Configure image resolution/quality using the `-q` / `--quality` flag.
- Support batch downloading from a text file (`-f` / `--file`).
- Clean console progress bar showing download status.

## Installation & Build
To build the project, you will need Go installed:

```bash
go build -o xvp.exe .
```

## Usage

### 1. Download Images
Download images/pictures from a tweet:
```bash
xvp.exe --picture https://x.com/username/status/123456789
# or:
xvp.exe -p https://x.com/username/status/123456789
```

### 2. Choose Image Quality/Resolution
You can configure the quality of downloaded images using the `-q` or `--quality` flag (defaults to `orig` — original uncompressed quality):
```bash
xvp.exe -p https://x.com/username/status/123456789 -q medium
```
Available quality values:
- `low` / `small` — low resolution
- `medium` — medium resolution
- `high` / `large` — high resolution
- `orig` / `original` — maximum (original) quality without compression (default)
- `thumb` — thumbnail

### 3. Download Videos
Download only video or GIF from a tweet:
```bash
xvp.exe --video https://x.com/username/status/123456789
# or:
xvp.exe -v https://x.com/username/status/123456789
```

### 4. Download All Media Content from a Post
If you run the utility by passing only the link, it will download both pictures and videos:
```bash
xvp.exe https://x.com/username/status/123456789
```

### 5. Batch Download from a File
You can specify a text file containing tweet links (separated by commas or on new lines):
```bash
xvp.exe --file links.txt
# or:
xvp.exe -f links.txt
```

You can also combine quality selection and media type filtering during batch downloading:
```bash
# Download only images in "medium" quality from links in the file:
xvp.exe -f links.txt -q medium -p

# Download only videos from links in the file:
xvp.exe -f links.txt -v
```