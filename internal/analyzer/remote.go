package analyzer

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// RemoteProject 远程项目支持
type RemoteProject struct {
	cacheDir string
}

// NewRemoteProject 创建远程项目处理器
func NewRemoteProject(cacheDir string) *RemoteProject {
	if cacheDir == "" {
		homeDir, _ := os.UserHomeDir()
		cacheDir = filepath.Join(homeDir, ".rebuild", "cache")
	}
	return &RemoteProject{cacheDir: cacheDir}
}

// IsRemoteURL 检查是否是远程 URL
func IsRemoteURL(path string) bool {
	// 支持的格式:
	// - https://github.com/user/repo
	// - git@github.com:user/repo.git
	// - github.com/user/repo
	patterns := []string{
		`^https?://`,
		`^git@`,
		`^github\.com/`,
		`^gitlab\.com/`,
		`^bitbucket\.org/`,
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, path); matched {
			return true
		}
	}
	return false
}

// NormalizeGitURL 规范化 Git URL
func NormalizeGitURL(url string) string {
	// 移除末尾的 .git
	url = strings.TrimSuffix(url, ".git")

	// 将简写格式转换为完整 HTTPS URL
	if strings.HasPrefix(url, "github.com/") {
		url = "https://" + url
	} else if strings.HasPrefix(url, "gitlab.com/") {
		url = "https://" + url
	} else if strings.HasPrefix(url, "bitbucket.org/") {
		url = "https://" + url
	}

	// 将 git@ 格式转换为 https
	if strings.HasPrefix(url, "git@github.com:") {
		url = strings.Replace(url, "git@github.com:", "https://github.com/", 1)
	} else if strings.HasPrefix(url, "git@gitlab.com:") {
		url = strings.Replace(url, "git@gitlab.com:", "https://gitlab.com/", 1)
	}

	return url
}

// ExtractRepoInfo 从 URL 提取仓库信息
func ExtractRepoInfo(url string) (owner, repo string, err error) {
	url = NormalizeGitURL(url)

	// 解析 https://github.com/user/repo 格式
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`https?://github\.com/([^/]+)/([^/]+)`),
		regexp.MustCompile(`https?://gitlab\.com/([^/]+)/([^/]+)`),
		regexp.MustCompile(`https?://bitbucket\.org/([^/]+)/([^/]+)`),
	}

	for _, pattern := range patterns {
		matches := pattern.FindStringSubmatch(url)
		if len(matches) >= 3 {
			return matches[1], matches[2], nil
		}
	}

	return "", "", fmt.Errorf("cannot parse repository URL: %s", url)
}

// GetCachePath 获取缓存路径
func (r *RemoteProject) GetCachePath(url string) string {
	// 使用 URL 的 hash 作为缓存目录名
	hash := sha256.Sum256([]byte(url))
	hashStr := fmt.Sprintf("%x", hash[:8])

	owner, repo, err := ExtractRepoInfo(url)
	if err != nil {
		return filepath.Join(r.cacheDir, hashStr)
	}

	return filepath.Join(r.cacheDir, fmt.Sprintf("%s-%s-%s", owner, repo, hashStr))
}

// Clone 克隆远程仓库
func (r *RemoteProject) Clone(url string) (string, error) {
	normalizedURL := NormalizeGitURL(url)
	cachePath := r.GetCachePath(normalizedURL)

	// 检查缓存是否存在
	if _, err := os.Stat(cachePath); err == nil {
		// 尝试更新
		if err := r.pull(cachePath); err != nil {
			// 更新失败，删除后重新克隆
			os.RemoveAll(cachePath)
		} else {
			return cachePath, nil
		}
	}

	// 创建缓存目录
	if err := os.MkdirAll(filepath.Dir(cachePath), 0755); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", err)
	}

	// 克隆仓库
	cmd := exec.Command("git", "clone", "--depth", "1", normalizedURL, cachePath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to clone repository: %w", err)
	}

	return cachePath, nil
}

// pull 更新仓库
func (r *RemoteProject) pull(path string) error {
	cmd := exec.Command("git", "-C", path, "pull", "--rebase")
	return cmd.Run()
}

// CleanCache 清理缓存
func (r *RemoteProject) CleanCache() error {
	return os.RemoveAll(r.cacheDir)
}

// ListCache 列出缓存的项目
func (r *RemoteProject) ListCache() ([]string, error) {
	entries, err := os.ReadDir(r.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var projects []string
	for _, entry := range entries {
		if entry.IsDir() {
			projects = append(projects, entry.Name())
		}
	}
	return projects, nil
}

// GetCacheSize 获取缓存大小
func (r *RemoteProject) GetCacheSize() (int64, error) {
	var size int64
	err := filepath.Walk(r.cacheDir, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}
