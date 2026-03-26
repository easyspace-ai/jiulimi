// Package clawhub is a minimal HTTP client for the ClawHub marketplace API (ChatClaw-compatible).
package clawhub

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const defaultBaseURL = "https://clawhub.ai/api/v1"

type throttle struct {
	mu          sync.Mutex
	lastReq     time.Time
	minInterval time.Duration
}

func (t *throttle) wait() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if elapsed := time.Since(t.lastReq); elapsed < t.minInterval {
		time.Sleep(t.minInterval - elapsed)
	}
	t.lastReq = time.Now()
}

var globalThrottle = &throttle{minInterval: 500 * time.Millisecond}

// RemoteSkill mirrors ChatClaw's marketplace list item.
type RemoteSkill struct {
	Slug        string `json:"slug"`
	DisplayName string `json:"displayName"`
	Summary     string `json:"summary"`
	Version     string `json:"version"`
	Downloads   int    `json:"downloads"`
	Installs    int    `json:"installs"`
	Stars       int    `json:"stars"`
	Installed   bool   `json:"installed"`
}

type ExploreResult struct {
	Items      []RemoteSkill `json:"items"`
	NextCursor string        `json:"nextCursor"`
}

type SkillDetail struct {
	Slug        string `json:"slug"`
	DisplayName string `json:"displayName"`
	Summary     string `json:"summary"`
	Version     string `json:"version"`
	Downloads   int    `json:"downloads"`
	Installs    int    `json:"installs"`
	Stars       int    `json:"stars"`
	Changelog   string `json:"changelog"`
	Installed   bool   `json:"installed"`
	OwnerName   string `json:"ownerName"`
	OwnerImage  string `json:"ownerImage"`
}

type FileInfo struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Client calls ClawHub HTTP APIs.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (c *Client) httpGet(rawURL string) ([]byte, error) {
	const maxRetries = 5
	const maxBackoff = 60 * time.Second
	backoff := 2 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		globalThrottle.wait()

		req, err := http.NewRequest(http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "lginx-gateway/1.0")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, err
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			resp.Body.Close()
			if attempt < maxRetries {
				wait := retryAfterFromHeaders(resp.Header, backoff)
				jitter := time.Duration(rand.Int63n(int64(wait/4) + 1))
				time.Sleep(wait + jitter)
				backoff = min(backoff*2, maxBackoff)
				continue
			}
			return nil, fmt.Errorf("rate limited (HTTP 429) after %d retries", maxRetries)
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body[:min(len(body), 512)]))
		}
		if err != nil {
			return nil, err
		}
		return body, nil
	}
	return nil, fmt.Errorf("unexpected retry loop exit")
}

func retryAfterFromHeaders(h http.Header, fallback time.Duration) time.Duration {
	if v := h.Get("Retry-After"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	if v := h.Get("RateLimit-Reset"); v != "" {
		if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	if v := h.Get("X-RateLimit-Reset"); v != "" {
		if epoch, err := strconv.ParseInt(v, 10, 64); err == nil {
			if d := time.Until(time.Unix(epoch, 0)); d > 0 {
				return d
			}
		}
	}
	return fallback
}

// Explore lists trending (or sorted) marketplace skills.
func (c *Client) Explore(limit int, sort, cursor string) (*ExploreResult, error) {
	if limit <= 0 {
		limit = 25
	}
	if sort == "" {
		sort = "trending"
	}
	params := url.Values{}
	params.Set("limit", strconv.Itoa(limit))
	params.Set("sort", sort)
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	u := fmt.Sprintf("%s/skills?%s", c.baseURL, params.Encode())

	body, err := c.httpGet(u)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Items      []struct {
			Slug        string            `json:"slug"`
			DisplayName string            `json:"displayName"`
			Summary     string            `json:"summary"`
			Tags        map[string]string `json:"tags"`
			Stats       struct {
				Downloads       int `json:"downloads"`
				InstallsAllTime int `json:"installsAllTime"`
				Stars           int `json:"stars"`
			} `json:"stats"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("explore response parse: %w", err)
	}

	items := make([]RemoteSkill, 0, len(resp.Items))
	for _, it := range resp.Items {
		ver := ""
		if it.Tags != nil {
			ver = it.Tags["latest"]
		}
		items = append(items, RemoteSkill{
			Slug:        it.Slug,
			DisplayName: it.DisplayName,
			Summary:     it.Summary,
			Version:     ver,
			Downloads:   it.Stats.Downloads,
			Installs:    it.Stats.InstallsAllTime,
			Stars:       it.Stats.Stars,
		})
	}
	return &ExploreResult{Items: items, NextCursor: resp.NextCursor}, nil
}

// Search searches the marketplace.
func (c *Client) Search(query string, limit int) ([]RemoteSkill, error) {
	if limit <= 0 {
		limit = 20
	}
	u := fmt.Sprintf("%s/search?q=%s&limit=%d", c.baseURL, url.QueryEscape(query), limit)
	body, err := c.httpGet(u)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Results []struct {
			Slug        string  `json:"slug"`
			DisplayName string  `json:"displayName"`
			Summary     string  `json:"summary"`
			Version     *string `json:"version"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("search response parse: %w", err)
	}
	out := make([]RemoteSkill, 0, len(resp.Results))
	for _, r := range resp.Results {
		ver := ""
		if r.Version != nil {
			ver = *r.Version
		}
		out = append(out, RemoteSkill{
			Slug:        r.Slug,
			DisplayName: r.DisplayName,
			Summary:     r.Summary,
			Version:     ver,
		})
	}
	return out, nil
}

// GetSkillDetail fetches skill detail including latest version string.
func (c *Client) GetSkillDetail(slug string) (*SkillDetail, error) {
	u := fmt.Sprintf("%s/skills/%s", c.baseURL, url.PathEscape(slug))
	body, err := c.httpGet(u)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Skill         clawHubSkillItem   `json:"skill"`
		LatestVersion *clawHubVersionObj `json:"latestVersion"`
		Owner         *clawHubOwner      `json:"owner"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("detail response parse: %w", err)
	}
	ver := ""
	changelog := ""
	if resp.LatestVersion != nil {
		ver = resp.LatestVersion.Version
		changelog = resp.LatestVersion.Changelog
	}
	detail := &SkillDetail{
		Slug:        resp.Skill.Slug,
		DisplayName: resp.Skill.DisplayName,
		Summary:     resp.Skill.Summary,
		Version:     ver,
		Downloads:   resp.Skill.Stats.Downloads,
		Installs:    resp.Skill.Stats.InstallsAllTime,
		Stars:       resp.Skill.Stats.Stars,
		Changelog:   changelog,
	}
	if resp.Owner != nil {
		detail.OwnerName = resp.Owner.DisplayName
		if detail.OwnerName == "" {
			detail.OwnerName = resp.Owner.Handle
		}
		detail.OwnerImage = resp.Owner.Image
	}
	return detail, nil
}

type clawHubSkillItem struct {
	Slug        string            `json:"slug"`
	DisplayName string            `json:"displayName"`
	Summary     string            `json:"summary"`
	Tags        map[string]string `json:"tags"`
	Stats       clawHubStats      `json:"stats"`
}

type clawHubStats struct {
	Downloads       int `json:"downloads"`
	InstallsAllTime int `json:"installsAllTime"`
	Stars           int `json:"stars"`
}

type clawHubVersionObj struct {
	Version   string            `json:"version"`
	Changelog string            `json:"changelog"`
	Files     []clawHubFileInfo `json:"files"`
}

type clawHubFileInfo struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type clawHubOwner struct {
	Handle      string `json:"handle"`
	DisplayName string `json:"displayName"`
	Image       string `json:"image"`
}

// GetVersionFiles returns file list for a skill version.
func (c *Client) GetVersionFiles(slug, version string) ([]FileInfo, error) {
	u := fmt.Sprintf("%s/skills/%s/versions/%s", c.baseURL, url.PathEscape(slug), url.PathEscape(version))
	body, err := c.httpGet(u)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Version clawHubVersionObj `json:"version"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	out := make([]FileInfo, 0, len(resp.Version.Files))
	for _, f := range resp.Version.Files {
		out = append(out, FileInfo{Path: f.Path, Size: f.Size})
	}
	return out, nil
}

// GetFileContent downloads one file from a skill version.
func (c *Client) GetFileContent(slug, version, filePath string) ([]byte, error) {
	params := url.Values{}
	params.Set("path", filePath)
	params.Set("version", version)
	u := fmt.Sprintf("%s/skills/%s/file?%s", c.baseURL, url.PathEscape(slug), params.Encode())
	return c.httpGet(u)
}
