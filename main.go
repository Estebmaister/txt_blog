package main

import (
	"fmt"
	"html"
	"html/template"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type post struct {
	FileName string
	Slug     string
	Title    string
	BodyHTML template.HTML
	Number   int
	HasNum   bool
	Index    int
}

type app struct {
	posts     []*post
	bySlug    map[string]*post
	templates *template.Template
}

type postPage struct {
	Post *post
	Prev *post
	Next *post
}

type notFoundPage struct {
	Path        string
	Latest      *post
	Suggestions []*post
}

func main() {
	posts, err := loadPosts("posts")
	if err != nil {
		log.Fatal(err)
	}
	templates, err := loadTemplates()
	if err != nil {
		log.Fatal(err)
	}

	a := &app{
		posts:     posts,
		bySlug:    make(map[string]*post, len(posts)),
		templates: templates,
	}
	for i, p := range posts {
		p.Index = i
		a.bySlug[p.Slug] = p
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/post/", a.servePost)
	mux.HandleFunc("/", a.serveIndex)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	log.Printf("serving %d posts on http://localhost%s/", len(posts), displayAddr(addr))
	if ip := lanIP(); ip != "" {
		log.Printf("LAN URL: http://%s%s/", ip, displayAddr(addr))
	}
	log.Fatal(http.ListenAndServe(addr, mux))
}

func loadTemplates() (*template.Template, error) {
	templates, err := template.ParseGlob(filepath.Join("templates", "*.html"))
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	for _, name := range []string{"index.html", "post.html", "post_nav.html", "404.html"} {
		if templates.Lookup(name) == nil {
			return nil, fmt.Errorf("missing template %s", name)
		}
	}

	return templates, nil
}

func loadPosts(dir string) ([]*post, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	posts := make([]*post, 0, len(entries))
	usedSlugs := map[string]int{}

	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(entry.Name()), ".txt") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}

		content := normalizeNewlines(string(data))
		number, hasNumber := leadingNumber(entry.Name())
		baseSlug := slugify(strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name())))
		slug := uniqueSlug(baseSlug, usedSlugs)

		posts = append(posts, &post{
			FileName: entry.Name(),
			Slug:     slug,
			Title:    extractTitle(content, entry.Name()),
			BodyHTML: template.HTML(renderContent(content)),
			Number:   number,
			HasNum:   hasNumber,
		})
	}

	sort.Slice(posts, func(i, j int) bool {
		a, b := posts[i], posts[j]
		if a.HasNum != b.HasNum {
			return a.HasNum
		}
		if a.HasNum && b.HasNum && a.Number != b.Number {
			return a.Number < b.Number
		}
		return strings.ToLower(a.FileName) < strings.ToLower(b.FileName)
	})

	return posts, nil
}

func (a *app) serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		a.serveNotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.templates.ExecuteTemplate(w, "index.html", map[string]any{"Posts": a.posts}); err != nil {
		log.Printf("render index: %v", err)
	}
}

func (a *app) servePost(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/post/")
	if slug == "" || strings.Contains(slug, "/") {
		a.serveNotFound(w, r)
		return
	}

	p, ok := a.bySlug[slug]
	if !ok {
		a.serveNotFound(w, r)
		return
	}

	page := postPage{Post: p}
	if p.Index > 0 {
		page.Prev = a.posts[p.Index-1]
	}
	if p.Index+1 < len(a.posts) {
		page.Next = a.posts[p.Index+1]
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.templates.ExecuteTemplate(w, "post.html", page); err != nil {
		log.Printf("render post %s: %v", p.Slug, err)
	}
}

func (a *app) serveNotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)

	suggestions := a.notFoundSuggestions()
	page := notFoundPage{Path: r.URL.Path, Suggestions: suggestions}
	if len(suggestions) > 0 {
		page.Latest = suggestions[0]
	}
	if err := a.templates.ExecuteTemplate(w, "404.html", page); err != nil {
		log.Printf("render 404 for %s: %v", r.URL.Path, err)
	}
}

func (a *app) notFoundSuggestions() []*post {
	const limit = 4
	if len(a.posts) == 0 {
		return nil
	}

	start := max(len(a.posts)-limit, 0)

	suggestions := make([]*post, 0, len(a.posts)-start)
	for i := len(a.posts) - 1; i >= start; i-- {
		suggestions = append(suggestions, a.posts[i])
	}
	return suggestions
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func leadingNumber(name string) (int, bool) {
	name = strings.TrimSpace(name)
	end := 0
	for end < len(name) && name[end] >= '0' && name[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(name[:end])
	return n, err == nil
}

func extractTitle(content, fileName string) string {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if title, ok := headingText(trimmed); ok {
			return title
		}
		if strings.HasPrefix(trimmed, "**") && strings.HasSuffix(trimmed, "**") && len(trimmed) > 4 {
			return strings.TrimSpace(trimmed[2 : len(trimmed)-2])
		}
		break
	}

	return strings.TrimSuffix(fileName, filepath.Ext(fileName))
}

func headingText(line string) (string, bool) {
	level := 0
	for level < len(line) && level < 3 && line[level] == '#' {
		level++
	}
	if level == 0 || level >= len(line) || line[level] != ' ' {
		return "", false
	}
	return strings.TrimSpace(line[level+1:]), true
}

func renderContent(content string) string {
	var out strings.Builder
	var paragraph []string

	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		out.WriteString("<p>")
		for i, line := range paragraph {
			if i > 0 {
				out.WriteString("<br>\n")
			}
			out.WriteString(renderInline(line))
		}
		out.WriteString("</p>\n")
		paragraph = paragraph[:0]
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			flushParagraph()
			continue
		}

		if text, ok := headingText(trimmed); ok {
			flushParagraph()
			level := strings.Count(trimmed[:strings.Index(trimmed, " ")], "#")
			out.WriteString(fmt.Sprintf("<h%d>%s</h%d>\n", level, renderInline(text), level))
			continue
		}

		paragraph = append(paragraph, trimmed)
	}

	flushParagraph()
	return out.String()
}

func renderInline(s string) string {
	var out strings.Builder

	for len(s) > 0 {
		if strings.HasPrefix(s, "**") {
			if end := strings.Index(s[2:], "**"); end >= 0 {
				inner := s[2 : 2+end]
				out.WriteString("<strong>")
				out.WriteString(renderInline(inner))
				out.WriteString("</strong>")
				s = s[2+end+2:]
				continue
			}
		}

		if strings.HasPrefix(s, "*") {
			if end := strings.Index(s[1:], "*"); end >= 0 {
				inner := s[1 : 1+end]
				out.WriteString("<em>")
				out.WriteString(html.EscapeString(inner))
				out.WriteString("</em>")
				s = s[1+end+1:]
				continue
			}
		}

		next := strings.Index(s, "*")
		if next == -1 {
			out.WriteString(html.EscapeString(s))
			break
		}
		if next == 0 {
			out.WriteString(html.EscapeString(s[:1]))
			s = s[1:]
			continue
		}
		out.WriteString(html.EscapeString(s[:next]))
		s = s[next:]
	}

	return out.String()
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var out strings.Builder
	lastDash := false

	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			out.WriteByte('-')
			lastDash = true
		}
	}

	slug := strings.Trim(out.String(), "-")
	if slug == "" {
		return "post"
	}
	return slug
}

func uniqueSlug(base string, used map[string]int) string {
	used[base]++
	if used[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, used[base])
}

func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return addr
	}
	if _, port, err := net.SplitHostPort(addr); err == nil {
		return ":" + port
	}
	return addr
}

func lanIP() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			if ipv4 := ip.To4(); ipv4 != nil {
				return ipv4.String()
			}
		}
	}
	return ""
}
