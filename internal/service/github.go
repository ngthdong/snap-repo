package service

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"snap-repo/internal/model"
	"strings"
	"sync"
)

const (
	userAgent  = "SnapRepo/2.0"
	maxWorkers = 10
)

// Parse GitHub URL provided by user
func ParseGitHubURL(raw string) (model.GitHubTarget, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.GitHubTarget{}, err
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 5 || parts[2] != "tree" {
		return model.GitHubTarget{}, fmt.Errorf(
			"Invalid URL format. Correct example: github.com/owner/repo/tree/branch/folder",
		)
	}
	return model.GitHubTarget{
		Owner:  parts[0],
		Repo:   parts[1],
		Branch: parts[3],
		Path:   strings.Join(parts[4:], "/"),
	}, nil
}

// Retrieve file list from GitHub API
func FetchFileTree(ctx context.Context, t model.GitHubTarget) ([]model.FileTask, error) {
	apiURL := fmt.Sprintf(
		"https://api.github.com/repos/%s/%s/git/trees/%s?recursive=1",
		t.Owner, t.Repo, t.Branch,
	)
	req, _ := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	req.Header.Set("User-Agent", userAgent)

	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API status: %s", resp.Status)
	}

	var treeResp model.GitTreeResponse
	if err := json.NewDecoder(resp.Body).Decode(&treeResp); err != nil {
		return nil, err
	}

	var tasks []model.FileTask
	cleanTargetPath := strings.Trim(t.Path, "/")

	for _, node := range treeResp.Tree {
		if node.Type == "blob" && strings.HasPrefix(node.Path, cleanTargetPath) {
			rawURL := fmt.Sprintf(
				"https://raw.githubusercontent.com/%s/%s/%s/%s",
				t.Owner, t.Repo, t.Branch, node.Path,
			)
			zipPath := strings.TrimPrefix(node.Path, cleanTargetPath+"/")
			tasks = append(tasks, model.FileTask{
				DownloadURL: rawURL,
				ZipPath:     zipPath,
			})
		}
	}
	return tasks, nil
}

// Download and zip files using streaming
func StreamZip(ctx context.Context, files []model.FileTask, zw *zip.Writer) {
	ch := make(chan model.FileTask, len(files))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for f := range ch {
				// Check for canceled context
				select {
				case <-ctx.Done():
					return
				default:
				}

				req, _ := http.NewRequestWithContext(ctx, "GET", f.DownloadURL, nil)
				resp, err := http.DefaultClient.Do(req)
				if err != nil || resp.StatusCode != 200 {
					if resp != nil {
						resp.Body.Close()
					}
					continue
				}

				mu.Lock()
				w, err := zw.Create(f.ZipPath)
				if err == nil {
					io.Copy(w, resp.Body)
				}
				mu.Unlock()
				resp.Body.Close()
			}
		}()
	}

	for _, f := range files {
		ch <- f
	}
	close(ch)
	wg.Wait()
}
