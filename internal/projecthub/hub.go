package projecthub

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

const ConfigFileName = ".project-hub.yaml"

// Hub manages project definitions
type Hub struct {
	rootProject  *Project            // The project where MCP server was started
	projects     map[string]*Project // All projects (root + references)
	projectPaths map[string]string   // Project ID -> absolute directory path
}

// NewHub creates a new Hub by loading project config from the specified directory
func NewHub(projectDir string) (*Hub, error) {
	h := &Hub{
		projects:     make(map[string]*Project),
		projectPaths: make(map[string]string),
	}

	if err := h.loadFromDirectory(projectDir, true); err != nil {
		return nil, err
	}

	return h, nil
}

// loadFromDirectory loads project config from a directory
func (h *Hub) loadFromDirectory(dir string, isRoot bool) error {
	// Expand ~ to home directory
	if strings.HasPrefix(dir, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		dir = filepath.Join(home, dir[1:])
	}

	// Make path absolute
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	configPath := filepath.Join(absDir, ConfigFileName)

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if isRoot {
			return fmt.Errorf("config file not found: %s", configPath)
		}
		// For references, just skip if not found
		return nil
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", configPath, err)
	}

	var config ProjectConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("failed to parse config file %s: %w", configPath, err)
	}

	// Validate project ID
	if config.Project.ID == "" {
		return fmt.Errorf("project ID is required in %s", configPath)
	}

	// Store project and its path
	project := &config.Project
	h.projects[project.ID] = project
	h.projectPaths[project.ID] = absDir

	if isRoot {
		h.rootProject = project
	}

	// Load referenced projects (only from root to avoid infinite recursion)
	if isRoot {
		for _, refPath := range config.References {
			if err := h.loadFromDirectory(refPath, false); err != nil {
				// Log warning but continue
				fmt.Fprintf(os.Stderr, "Warning: failed to load reference %s: %v\n", refPath, err)
			}
		}
	}

	return nil
}

// GetProject returns a project by ID
func (h *Hub) GetProject(id string) (*Project, bool) {
	project, ok := h.projects[id]
	return project, ok
}

// GetProjectPath returns the absolute directory path for a project
func (h *Hub) GetProjectPath(id string) (string, bool) {
	path, ok := h.projectPaths[id]
	return path, ok
}

// GetRootProject returns the root project (where MCP server was started)
func (h *Hub) GetRootProject() *Project {
	return h.rootProject
}

// ListProjects returns a list of all project summaries
func (h *Hub) ListProjects() []ProjectSummary {
	summaries := make([]ProjectSummary, 0, len(h.projects))
	for _, p := range h.projects {
		summaries = append(summaries, ProjectSummary{
			ID:          p.ID,
			Name:        p.Name,
			Type:        p.Type,
			Description: p.Description,
			IsRoot:      p == h.rootProject,
		})
	}
	return summaries
}

// ProjectSummary is a brief overview of a project
type ProjectSummary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	IsRoot      bool   `json:"is_root"`
}

// SearchProjects searches projects by keyword in name, description, or tech stack
func (h *Hub) SearchProjects(keyword string) []ProjectSummary {
	keyword = strings.ToLower(keyword)
	var results []ProjectSummary

	for _, p := range h.projects {
		if h.projectMatches(p, keyword) {
			results = append(results, ProjectSummary{
				ID:          p.ID,
				Name:        p.Name,
				Type:        p.Type,
				Description: p.Description,
				IsRoot:      p == h.rootProject,
			})
		}
	}

	return results
}

// projectMatches checks if a project matches the search keyword
func (h *Hub) projectMatches(p *Project, keyword string) bool {
	if strings.Contains(strings.ToLower(p.Name), keyword) {
		return true
	}
	if strings.Contains(strings.ToLower(p.Description), keyword) {
		return true
	}
	if strings.Contains(strings.ToLower(p.Type), keyword) {
		return true
	}
	for _, tech := range p.TechStack {
		if strings.Contains(strings.ToLower(tech), keyword) {
			return true
		}
	}
	return false
}

// ReadProjectFile reads a file from the specified project
func (h *Hub) ReadProjectFile(projectID, filePath string, maxLines int) (string, error) {
	basePath, ok := h.projectPaths[projectID]
	if !ok {
		return "", fmt.Errorf("project not found: %s", projectID)
	}

	// Prevent path traversal attacks
	fullPath := filepath.Join(basePath, filePath)
	if !strings.HasPrefix(fullPath, basePath) {
		return "", fmt.Errorf("invalid file path: path traversal not allowed")
	}

	// Check if file exists
	info, err := os.Stat(fullPath)
	if err != nil {
		return "", fmt.Errorf("file not found: %s", filePath)
	}
	if info.IsDir() {
		return "", fmt.Errorf("path is a directory, not a file: %s", filePath)
	}

	// Read file with line limit
	file, err := os.Open(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	if maxLines <= 0 {
		maxLines = 500 // Default limit
	}

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() && len(lines) < maxLines {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	result := strings.Join(lines, "\n")
	if len(lines) == maxLines {
		result += fmt.Sprintf("\n\n... (truncated at %d lines)", maxLines)
	}

	return result, nil
}

// FileInfo represents information about a file
type FileInfo struct {
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

// ListProjectFiles lists files in the specified project directory
func (h *Hub) ListProjectFiles(projectID, subPath string, maxDepth int) ([]FileInfo, error) {
	basePath, ok := h.projectPaths[projectID]
	if !ok {
		return nil, fmt.Errorf("project not found: %s", projectID)
	}

	targetPath := basePath
	if subPath != "" {
		targetPath = filepath.Join(basePath, subPath)
		// Prevent path traversal
		if !strings.HasPrefix(targetPath, basePath) {
			return nil, fmt.Errorf("invalid path: path traversal not allowed")
		}
	}

	if maxDepth <= 0 {
		maxDepth = 3 // Default depth
	}

	var files []FileInfo
	baseDepth := strings.Count(targetPath, string(os.PathSeparator))

	err := filepath.Walk(targetPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip files with errors
		}

		// Skip hidden files and common non-essential directories
		name := info.Name()
		if strings.HasPrefix(name, ".") && name != "." {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Skip common non-essential directories
		if info.IsDir() {
			switch name {
			case "node_modules", "vendor", "__pycache__", ".git", "build", "dist", "target":
				return filepath.SkipDir
			}
		}

		// Check depth
		currentDepth := strings.Count(path, string(os.PathSeparator)) - baseDepth
		if currentDepth > maxDepth {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Get relative path
		relPath, err := filepath.Rel(basePath, path)
		if err != nil {
			return nil
		}

		if relPath == "." {
			return nil
		}

		files = append(files, FileInfo{
			Path:  relPath,
			IsDir: info.IsDir(),
			Size:  info.Size(),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	return files, nil
}

// SearchMatch represents a search match in a file
type SearchMatch struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Content string `json:"content"`
}

// SearchProjectCode searches for a pattern in the project's code
func (h *Hub) SearchProjectCode(projectID, pattern string, maxResults int) ([]SearchMatch, error) {
	basePath, ok := h.projectPaths[projectID]
	if !ok {
		return nil, fmt.Errorf("project not found: %s", projectID)
	}

	regex, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}

	if maxResults <= 0 {
		maxResults = 50 // Default limit
	}

	var matches []SearchMatch

	err = filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		// Skip hidden files and directories
		if strings.Contains(path, "/.") {
			return nil
		}

		// Skip non-essential directories
		for _, skip := range []string{"/node_modules/", "/vendor/", "/__pycache__/", "/.git/", "/build/", "/dist/", "/target/"} {
			if strings.Contains(path, skip) {
				return nil
			}
		}

		// Skip binary and large files
		if info.Size() > 1024*1024 { // 1MB limit
			return nil
		}

		// Check file extension for text files
		ext := strings.ToLower(filepath.Ext(path))
		textExtensions := map[string]bool{
			".go": true, ".py": true, ".js": true, ".ts": true, ".jsx": true, ".tsx": true,
			".java": true, ".kt": true, ".swift": true, ".dart": true, ".rb": true,
			".rs": true, ".c": true, ".cpp": true, ".h": true, ".hpp": true,
			".json": true, ".yaml": true, ".yml": true, ".toml": true, ".xml": true,
			".md": true, ".txt": true, ".sql": true, ".sh": true, ".bash": true,
			".html": true, ".css": true, ".scss": true, ".less": true,
			".proto": true, ".graphql": true, ".vue": true, ".svelte": true,
		}

		if !textExtensions[ext] && ext != "" {
			return nil
		}

		// Search in file
		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		relPath, _ := filepath.Rel(basePath, path)
		scanner := bufio.NewScanner(file)
		lineNum := 0

		for scanner.Scan() {
			lineNum++
			line := scanner.Text()

			if regex.MatchString(line) {
				matches = append(matches, SearchMatch{
					File:    relPath,
					Line:    lineNum,
					Content: truncateString(line, 200),
				})

				if len(matches) >= maxResults {
					return filepath.SkipAll
				}
			}
		}

		return nil
	})

	if err != nil && err != filepath.SkipAll {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	return matches, nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
