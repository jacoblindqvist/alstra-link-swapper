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

### Option 1: Railway (Recommended for Cloud)

1. Push this repository to GitHub
2. Create a new project on Railway.app
3. Click "Deploy from GitHub repo"
4. Railway will auto-detect the Dockerfile and deploy

The service will be accessible at the Railway-generated URL.

### Option 2: Using Docker Compose

```bash
docker-compose up -d
```

Access at: http://localhost:8080

### Option 3: Using Docker

```bash
docker build -t link-swapper .
docker run -d -p 8080:8080 --name link-swapper link-swapper
```

Access at: http://localhost:8080

### Option 4: Running Locally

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

The service runs on port 8080 by default. You can configure using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Port to listen on |
| `HOST` | `0.0.0.0` | Host to bind to |

**Example:**
```bash
docker run -d -p 3000:8080 -e HOST=0.0.0.0 -e PORT=8080 link-swapper
```

**Railway:** These variables are automatically configured via `railway.toml`.

## Building from Source

```bash
go build -o link-swapper main.go
./link-swapper
```

## Docker Image Size

The multi-stage build creates a minimal image (~15MB) using Alpine Linux.

## License

MIT
