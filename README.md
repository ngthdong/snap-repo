# SnapRepo

> **Download specific folders from GitHub repositories instantly without cloning.**

**SnapRepo** is a lightweight, high-performance tool written in Go that allows users to download a specific subdirectory from a GitHub repository as a `.zip` file. It solves the problem of having to clone an entire massive repository just to get a few files.

![SnapRepo Demo](assets/demo.png)

## Key Features

* **Ultra Fast:** Uses GitHub Git Tree API (`recursive=1`) to fetch the file structure in a **single request**, avoiding rate limits caused by recursive API calls.
* **Concurrent Downloading:** Implements a Worker Pool pattern to download multiple files in parallel using `raw.githubusercontent.com`.
* **Smart Compression:** Streams files directly into a ZIP archive with low memory footprint.
* **Clean UI:** Simple and responsive HTML/CSS interface for easy interaction.
* **No External Dependencies:** Built entirely using the Go Standard Library.

## Project Structure

This project follows the **Standard Go Project Layout**:

```text
snap-repo/
├── cmd/
│   └── server/
│       └── main.go       # Entry point
├── internal/
│   ├── model/            # Data structures
│   ├── service/          # Core logic (GitHub API, Zip streaming)
│   └── handler/          # HTTP handlers
├── static/               # Frontend UI
├── go.mod                # Module definition
└── README.md             # Documentation
```
## Installation
### Clone the repository 
```bash
https://github.com/ngthdong/snap-repo.git
```
### Running the project 
```bash
go run cmd/server/main.go
```