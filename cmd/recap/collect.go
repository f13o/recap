package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func collect(dir string, since, until time.Time) (report, error) {
	r := report{Since: since, Until: until, Projects: []*project{}}
	root, err := filepath.Abs(dir)
	if err != nil {
		return r, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return r, err
	}
	projects := map[string]*project{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if path == root {
				return fmt.Errorf("%s no es un directorio", root)
			}
			return nil
		}
		if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "vendor") {
			return filepath.SkipDir
		}
		_, gitErr := os.Stat(filepath.Join(path, ".git"))
		_, jotErr := os.Stat(filepath.Join(path, "jots"))
		_, nestedErr := os.Stat(filepath.Join(path, "jots", ".git"))
		if gitErr == nil || jotErr == nil && nestedErr != nil {
			projects[path] = &project{Path: path}
		}
		if gitErr == nil {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return r, err
	}
	var wg sync.WaitGroup
	limit := make(chan struct{}, 6)
	for _, p := range projects {
		limit <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-limit }()
			if _, err := os.Stat(filepath.Join(p.Path, ".git")); err == nil {
				if err := r.git(p, projects); err != nil {
					fmt.Fprintln(os.Stderr, p.Path, err)
				}
			}
			if err := r.jots(p); err != nil {
				fmt.Fprintln(os.Stderr, p.Path, err)
			}
		}()
	}
	wg.Wait()
	for _, p := range projects {
		if len(p.Events) > 0 {
			r.Projects = append(r.Projects, p)
		}
	}
	r.sort()
	return r, nil
}

func git(path string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = path
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C")
	data, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(data), nil
}

func (r *report) git(p *project, projects map[string]*project) error {
	refs := []string{"--branches", "HEAD"}
	if info, err := os.Stat(filepath.Join(p.Path, ".git")); err == nil && !info.IsDir() {
		common, err := git(p.Path, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return fmt.Errorf("no se pudo resolver el worktree. Revisa la ruta en .git")
		}
		if projects[filepath.Dir(strings.TrimSpace(common))] != nil {
			refs = nil
		} else {
			refs = []string{"HEAD"}
		}
	}
	status, err := git(p.Path, "status", "--porcelain=v1", "--branch", "--no-renames", "-z")
	if err != nil {
		return err
	}
	head, changes, _ := strings.Cut(status, "\x00")
	branch, _, _ := strings.Cut(strings.TrimPrefix(head, "## "), "...")
	p.Branch = strings.TrimPrefix(branch, "No commits yet on ")
	for _, line := range strings.Split(changes, "\x00") {
		if len(line) < 4 {
			continue
		}
		path := strings.TrimSuffix(line[3:], "/")
		if path == "jots" || strings.HasPrefix(path, "jots/") {
			continue
		}
		if info, err := os.Lstat(filepath.Join(p.Path, path)); err == nil {
			r.add(p, event{info.ModTime(), "local", path, strings.TrimSpace(line[:2])})
		}
	}
	if len(refs) == 0 || strings.HasPrefix(branch, "No commits yet on ") {
		return nil
	}
	email, err := git(p.Path, "config", "user.email")
	if err != nil {
		return fmt.Errorf("sin correo de autor en Git")
	}
	log, err := git(p.Path, append([]string{"log", "--since=" + r.Since.Format(time.RFC3339), "--format=%cI%x00%ae%x00%h%x00%s"}, refs...)...)
	if err != nil {
		return err
	}
	for _, line := range strings.Split(log, "\n") {
		parts := strings.SplitN(line, "\x00", 4)
		if len(parts) != 4 || !strings.EqualFold(parts[1], strings.TrimSpace(email)) {
			continue
		}
		at, err := time.Parse(time.RFC3339, parts[0])
		if err != nil {
			return err
		}
		r.add(p, event{at, "commit", parts[2], parts[3]})
	}
	return nil
}

func (r *report) jots(p *project) error {
	dir := filepath.Join(p.Path, "jots")
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
		return nil
	}
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !d.Type().IsRegular() || filepath.Ext(path) != ".md" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.ModTime().Before(r.Since) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var title, heading string
		var tasks []string
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "# ") && heading == "" {
				heading = line[2:]
			}
			if strings.HasPrefix(line, "title: ") && title == "" {
				title = line[7:]
			}
			if strings.HasPrefix(line, "- [ ] ") || strings.HasPrefix(line, "- [x] ") || strings.HasPrefix(line, "- [X] ") {
				tasks = append(tasks, line)
			}
		}
		if title == "" {
			title = heading
		}
		rel, _ := filepath.Rel(p.Path, path)
		r.add(p, event{info.ModTime(), "jot", rel, short(title+" "+strings.Join(tasks, " "), 1200)})
		return nil
	})
}
