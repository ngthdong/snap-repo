package handler

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"snap-repo/internal/service"
	"strings"
	"time"
)

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	target, err := service.ParseGitHubURL(req.URL)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid URL: %v", err), http.StatusBadRequest)
		return
	}

	log.Printf("Downloading: %s/%s -> %s", target.Repo, target.Branch, target.Path)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	files, err := service.FetchFileTree(ctx, target)
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Failed to fetch file list: %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	if len(files) == 0 {
		http.Error(
			w,
			"No files found in the specified directory",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	var filename string
    if target.Path == "" {
        filename = fmt.Sprintf("%s.zip", target.Repo)
    } else {
        filename = fmt.Sprintf("%s-%s.zip", target.Repo, strings.ReplaceAll(strings.Trim(target.Path, "/"), "/", "-"))
    }
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="%s"`, filename),
	)

	zw := zip.NewWriter(w)
	defer zw.Close()

	service.StreamZip(ctx, files, zw)
}
