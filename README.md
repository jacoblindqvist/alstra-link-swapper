# Link Swapper

A simple Go web service that replaces `_solkompaniet_se` with `_alstraenergy_se` in SharePoint URLs.

## Features

- Simple web interface for swapping SharePoint URLs
- One-click copy to clipboard
- Input validation
- Docker container ready
- Mobile-responsive design
- Minimal dependencies (Go stdlib only)

## Quick Start

### Option 1: Using Docker Compose (Recommended)

```bash
docker-compose up -d
```

Access at: http://localhost:8080

### Option 2: Using Docker

```bash
docker build -t link-swapper .
docker run -d -p 8080:8080 --name link-swapper link-swapper
```

Access at: http://localhost:8080

### Option 3: Running Locally

```bash
go run main.go
```

Access at: http://localhost:8080

## Usage

1. Open the web interface in your browser
2. Paste your SharePoint URL in the text area
3. Click "Swap Link"
4. Copy the fixed link using "Copy to Clipboard"

## Example

**Input:**
```
https://solkompaniet365-my.sharepoint.com/:x:/r/personal/josefine_almrin_solkompaniet_se/_layouts/15/Doc.aspx...
```

**Output:**
```
https://solkompaniet365-my.sharepoint.com/:x:/r/personal/josefine_almrin_alstraenergy_se/_layouts/15/Doc.aspx...
```

## Configuration

The service runs on port 8080 by default. You can change this using the `PORT` environment variable:

```bash
docker run -d -p 3000:8080 -e PORT=8080 link-swapper
```

## Building from Source

```bash
go build -o link-swapper main.go
./link-swapper
```

## Docker Image Size

The multi-stage build creates a minimal image (~15MB) using Alpine Linux.

## License

MIT
