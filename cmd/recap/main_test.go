package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestGitAndJots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	repo := filepath.Join(home, "repo")
	wt := filepath.Join(home, "otra")
	write(t, filepath.Join(repo, "archivo"), "primera")
	for _, args := range [][]string{
		{"init", "-b", "main"}, {"config", "user.email", "test@example.org"}, {"config", "user.name", "Test"},
		{"add", "archivo"}, {"commit", "-m", "propio"}, {"commit", "--allow-empty", "--author=Otra <otra@example.org>", "-m", "ajeno"},
		{"worktree", "add", "-b", "cambios", wt},
	} {
		if _, err := git(repo, args...); err != nil {
			t.Fatal(args, err)
		}
	}
	write(t, filepath.Join(wt, "archivo"), "segunda")
	write(t, filepath.Join(repo, "jots", "tasks", "hoy.md"), "# Tareas\n- [ ] revisar\n- [x] lista")
	old := filepath.Join(repo, "jots", "otra.md")
	write(t, old, "# Vieja")
	if err := os.Chtimes(old, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	r, err := collect(home, now.Add(-time.Hour), now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range r.Projects {
		for _, e := range p.Events {
			got = append(got, strings.Join([]string{p.Branch, e.Source, e.Text}, " "))
		}
	}
	slices.Sort(got)
	want := []string{"cambios local M", "main commit propio", "main jot Tareas - [ ] revisar - [x] lista"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
