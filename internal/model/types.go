package model

type GitHubTarget struct {
	Owner  string
	Repo   string
	Branch string
	Path   string
}

type RepoInfo struct {
	DefaultBranch string `json:"default_branch"`
}

type GitTreeResponse struct {
	Tree []GitNode `json:"tree"`
}

type GitNode struct {
	Path string `json:"path"`
	Type string `json:"type"`
}

type FileTask struct {
	DownloadURL string
	ZipPath     string
}