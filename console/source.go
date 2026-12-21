package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Node is one folder in the scripts repo that has an info.json.
type Node struct {
	Name        string            `json:"name"`
	CPU         string            `json:"cpu"`
	RAM         string            `json:"ram"`
	Disk        string            `json:"disk"`
	OS          string            `json:"os"`
	Description string            `json:"description"`
	Guide       string            `json:"guide"`      // optional link to the airdrops.io guide
	Containers  []string          `json:"containers"` // docker containers, for the "my" command
	Dir         string            `json:"-"`
	Actions     map[string]string `json:"-"` // action -> file path in repo
}

type OtherScript struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	File        string `json:"file"`
}

type SystemCommand struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Command     string `json:"command"`
}

// actionPrefixes are the standard actions, shown first and in this order.
// Any other <Action>-<Node>.sh file in a node folder becomes an extra action
// (for example Vouchers-Flop.sh -> "vouchers").
var actionPrefixes = []string{"Install", "Status", "Logs", "Update", "Delete"}

// actionNames lists a node's actions: standard ones first, then extras A-Z.
func (n *Node) actionNames() []string {
	var out []string
	seen := map[string]bool{}
	for _, p := range actionPrefixes {
		k := strings.ToLower(p)
		if _, ok := n.Actions[k]; ok {
			out = append(out, k)
			seen[k] = true
		}
	}
	var extra []string
	for k := range n.Actions {
		if !seen[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(extra)
	return append(out, extra...)
}

// Source gives access to the scripts repo, either on GitHub or in a local folder.
type Source interface {
	Describe() string
	Paths() ([]string, error) // every file path in the repo, slash separated
	Read(path string) ([]byte, error)
}

// ---------- local folder ----------

type localSource struct{ root string }

func (l localSource) Describe() string { return "local: " + l.root }

func (l localSource) Paths() ([]string, error) {
	var out []string
	err := filepath.Walk(l.root, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() && strings.HasPrefix(fi.Name(), ".") && p != l.root {
			return filepath.SkipDir
		}
		if !fi.IsDir() {
			rel, _ := filepath.Rel(l.root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out, err
}

func (l localSource) Read(path string) ([]byte, error) {
	return os.ReadFile(filepath.Join(l.root, filepath.FromSlash(path)))
}

// ---------- GitHub ----------

type githubSource struct {
	repo, branch, token string
	commit              string // the ref resolved to a commit, so one session never mixes versions
	client              *http.Client
}

func newGitHubSource(repo, branch, token string) *githubSource {
	return &githubSource{repo: repo, branch: branch, token: token, client: &http.Client{Timeout: 30 * time.Second}}
}

func (g *githubSource) Describe() string {
	s := "github.com/" + g.repo + " (" + g.branch
	if g.commit != "" && g.commit != g.branch {
		s += " @ " + g.commit[:min(7, len(g.commit))]
	}
	s += ")"
	if g.token != "" {
		s += " · token"
	}
	return s
}

func (g *githubSource) get(url, accept string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "airdropsionodes/"+version)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if g.token != "" {
		req.Header.Set("Authorization", "Bearer "+g.token)
	}
	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxScriptBytes*8))
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == 404:
		return nil, fmt.Errorf("not found (404). Private repo? Set AIRDROPSIONODES_GITHUB_TOKEN")
	case resp.StatusCode == 401:
		return nil, errors.New("GitHub token rejected (401)")
	case resp.StatusCode == 403 || resp.StatusCode == 429:
		return nil, fmt.Errorf("GitHub refused the request (%d), probably the rate limit. Set AIRDROPSIONODES_GITHUB_TOKEN or try later", resp.StatusCode)
	case resp.StatusCode >= 300:
		return nil, fmt.Errorf("GitHub answered %d", resp.StatusCode)
	}
	return body, nil
}

// pin resolves the branch or tag to a commit SHA. Every later read uses that SHA.
func (g *githubSource) pin() error {
	body, err := g.get(fmt.Sprintf("https://api.github.com/repos/%s/commits/%s", g.repo, g.branch), "application/vnd.github.sha")
	if err != nil {
		return err
	}
	sha := strings.TrimSpace(string(body))
	if len(sha) != 40 {
		return fmt.Errorf("could not resolve %s to a commit", g.branch)
	}
	g.commit = sha
	return nil
}

func (g *githubSource) ref() string {
	if g.commit != "" {
		return g.commit
	}
	return g.branch
}

func (g *githubSource) Paths() ([]string, error) {
	if err := g.pin(); err != nil {
		return nil, err
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/git/trees/%s?recursive=1", g.repo, g.ref())
	body, err := g.get(url, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var tree struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.Unmarshal(body, &tree); err != nil {
		return nil, fmt.Errorf("unexpected answer from GitHub: %v", err)
	}
	var out []string
	for _, t := range tree.Tree {
		if t.Type == "blob" {
			out = append(out, t.Path)
		}
	}
	return out, nil
}

func (g *githubSource) Read(path string) ([]byte, error) {
	if g.token != "" { // private repos: contents API with the raw media type
		return g.get(fmt.Sprintf("https://api.github.com/repos/%s/contents/%s?ref=%s", g.repo, path, g.ref()), "application/vnd.github.raw")
	}
	return g.get(fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s", g.repo, g.ref(), path), "")
}

// ---------- catalog ----------

// Catalog is everything loaded from the repo, cached until "refresh".
type Catalog struct {
	Nodes  []*Node
	Other  []OtherScript
	System []SystemCommand
	byKey  map[string]*Node
}

func (c *Catalog) Find(name string) *Node {
	if c == nil {
		return nil
	}
	return c.byKey[strings.ToLower(name)]
}

func loadCatalog(src Source) (*Catalog, error) {
	paths, err := src.Paths()
	if err != nil {
		return nil, err
	}
	set := map[string]bool{}
	for _, p := range paths {
		set[p] = true
	}
	cat := &Catalog{byKey: map[string]*Node{}}

	// Nodes: every top-level folder (except Other) with an info.json.
	for _, p := range paths {
		parts := strings.Split(p, "/")
		if len(parts) != 2 || parts[1] != "info.json" || strings.EqualFold(parts[0], "Other") {
			continue
		}
		dir := parts[0]
		n := &Node{Name: dir, Dir: dir, Actions: map[string]string{}}
		if raw, err := src.Read(p); err == nil {
			_ = json.Unmarshal(raw, n)
			if strings.TrimSpace(n.Name) == "" {
				n.Name = dir
			}
		}
		suffix := "-" + dir + ".sh"
		for _, f := range paths {
			if !strings.HasPrefix(f, dir+"/") || !strings.HasSuffix(f, suffix) {
				continue
			}
			base := strings.TrimSuffix(strings.TrimPrefix(f, dir+"/"), suffix)
			if base == "" || strings.ContainsAny(base, "/ ") {
				continue
			}
			n.Actions[strings.ToLower(base)] = f
		}
		cat.Nodes = append(cat.Nodes, n)
		cat.byKey[strings.ToLower(n.Name)] = n
		cat.byKey[strings.ToLower(dir)] = n
	}
	sort.Slice(cat.Nodes, func(i, j int) bool { return strings.ToLower(cat.Nodes[i].Name) < strings.ToLower(cat.Nodes[j].Name) })

	// Utility scripts: Other/info.json
	if set["Other/info.json"] {
		if raw, err := src.Read("Other/info.json"); err == nil {
			var o struct {
				Scripts []OtherScript `json:"scripts"`
			}
			if json.Unmarshal(raw, &o) == nil {
				for _, s := range o.Scripts {
					if !strings.Contains(s.File, "/") {
						s.File = "Other/" + s.File
					}
					cat.Other = append(cat.Other, s)
				}
			}
		}
	}

	// Diagnostics: system-commands.json
	if set["system-commands.json"] {
		if raw, err := src.Read("system-commands.json"); err == nil {
			var s struct {
				Commands []SystemCommand `json:"commands"`
			}
			if json.Unmarshal(raw, &s) == nil {
				cat.System = s.Commands
			}
		}
	}
	return cat, nil
}
