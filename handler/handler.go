package handler

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"
)

// Handler handles HTTP requests
type Handler struct {
	rootDir    string
	templateFS embed.FS
	staticFS   embed.FS
	template   *template.Template
}

// FileInfo represents a file in the sidebar
type FileInfo struct {
	Name     string
	Path     string
	IsDir    bool
	Children []FileInfo
}

// PageData represents the data passed to the template
type PageData struct {
	Title       string
	Content     string
	Files       []FileInfo
	CurrentPath string
	Git         GitChanges
}

// New creates a new handler
func New(rootDir string, templateFS, staticFS embed.FS) *Handler {
	tmpl, err := template.New("layout.html").Funcs(template.FuncMap{"fileURL": fileURL}).ParseFS(templateFS, "template/layout.html")
	if err != nil {
		panic(fmt.Sprintf("Failed to parse template: %v", err))
	}

	return &Handler{
		rootDir:    rootDir,
		templateFS: templateFS,
		staticFS:   staticFS,
		template:   tmpl,
	}
}

// ServeHTTP handles HTTP requests
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Clean the path so that ".." cannot escape the root directory
	urlPath := path.Clean("/" + r.URL.Path)

	// Serve embedded assets; other paths under /static/ are files in the root directory
	if strings.HasPrefix(urlPath, "/static/") && h.serveStatic(w, urlPath) {
		return
	}

	// Convert URL path to file path
	filePath := filepath.Join(h.rootDir, strings.TrimPrefix(urlPath, "/"))

	// Check if path exists
	info, err := os.Stat(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// If directory, look for index.md or README.md
	if info.IsDir() {
		indexPath := filepath.Join(filePath, "index.md")
		if _, err := os.Stat(indexPath); err == nil {
			filePath = indexPath
			urlPath = path.Join(urlPath, "index.md")
		} else {
			readmePath := filepath.Join(filePath, "README.md")
			if _, err := os.Stat(readmePath); err == nil {
				filePath = readmePath
				urlPath = path.Join(urlPath, "README.md")
			} else {
				// No index file found, redirect to first available markdown
				dirPrefix := strings.TrimPrefix(urlPath, "/")
				localFiles := h.getFileListRecursive(h.loadGitignore(), filePath, dirPrefix)
				if first := findFirstMarkdown(localFiles); first != "" {
					http.Redirect(w, r, fileURL(first), http.StatusFound)
					return
				}
				h.renderError(w, http.StatusNotFound, "No markdown files found in this directory")
				return
			}
		}
	}

	// Only serve .md files
	if !isMarkdown(filePath) {
		http.NotFound(w, r)
		return
	}

	// Read markdown content
	content, err := os.ReadFile(filePath)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, fmt.Sprintf("Error reading file: %v", err))
		return
	}

	// Get file list for sidebar
	files := h.getFileList()

	// Prepare page data
	pageData := PageData{
		Title:       filepath.Base(filePath),
		Content:     string(content),
		Files:       files,
		CurrentPath: strings.TrimPrefix(urlPath, "/"),
		Git:         h.getGitChanges(),
	}

	// Render template
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.template.Execute(w, pageData); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// serveStatic serves the file from embedded FS and reports whether it exists
func (h *Handler) serveStatic(w http.ResponseWriter, urlPath string) bool {
	staticPath := strings.TrimPrefix(urlPath, "/")

	content, err := fs.ReadFile(h.staticFS, staticPath)
	if err != nil {
		return false
	}

	if contentType := mime.TypeByExtension(path.Ext(staticPath)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}

	w.Write(content)
	return true
}

// isMarkdown reports whether the file name has the .md extension in any case
func isMarkdown(name string) bool {
	return strings.EqualFold(filepath.Ext(name), ".md")
}

// loadGitignore reads the root .gitignore on every call so that edits apply without a restart
func (h *Handler) loadGitignore() *gitignore.GitIgnore {
	gi, err := gitignore.CompileIgnoreFile(filepath.Join(h.rootDir, ".gitignore"))
	if err != nil {
		return nil
	}
	return gi
}

// getFileList recursively gets markdown files
func (h *Handler) getFileList() []FileInfo {
	return h.getFileListRecursive(h.loadGitignore(), h.rootDir, "")
}

// getFileListRecursive recursively builds the file tree
func (h *Handler) getFileListRecursive(gi *gitignore.GitIgnore, dir, prefix string) []FileInfo {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	var files []FileInfo
	for _, entry := range entries {
		name := entry.Name()

		// Skip hidden files and directories
		if strings.HasPrefix(name, ".") {
			continue
		}

		fullPath := filepath.Join(dir, name)
		urlPath := path.Join(prefix, name)

		// Skip files/directories matching .gitignore patterns
		if gi != nil && gi.MatchesPath(urlPath) {
			continue
		}

		if entry.IsDir() {
			children := h.getFileListRecursive(gi, fullPath, urlPath)
			if len(children) > 0 { // Only include directories with markdown files
				files = append(files, FileInfo{
					Name:     name,
					Path:     urlPath,
					IsDir:    true,
					Children: children,
				})
			}
		} else if isMarkdown(name) {
			files = append(files, FileInfo{
				Name:  name,
				Path:  urlPath,
				IsDir: false,
			})
		}
	}

	// Sort files: directories first, then files, both alphabetically
	sort.Slice(files, func(i, j int) bool {
		if files[i].IsDir != files[j].IsDir {
			return files[i].IsDir
		}
		return files[i].Name < files[j].Name
	})

	return files
}

// fileURL returns the escaped URL of a file path relative to the root directory
func fileURL(filePath string) string {
	return (&url.URL{Path: "/" + filePath}).EscapedPath()
}

// findFirstMarkdown returns the path of the first markdown file in the tree
func findFirstMarkdown(files []FileInfo) string {
	for _, f := range files {
		if !f.IsDir {
			return f.Path
		}
		if child := findFirstMarkdown(f.Children); child != "" {
			return child
		}
	}
	return ""
}

// renderError renders an error page with the given status code
func (h *Handler) renderError(w http.ResponseWriter, status int, message string) {
	pageData := PageData{
		Title:   "Error",
		Content: fmt.Sprintf("# Error\n\n%s", message),
		Files:   h.getFileList(),
		Git:     h.getGitChanges(),
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	h.template.Execute(w, pageData)
}
