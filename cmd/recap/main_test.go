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

func TestDisplayPath(t *testing.T) {
	home := t.TempDir()
	for path, want := range map[string]string{
		home:                           "⌂",
		filepath.Join(home, "ws", "w"): filepath.Join("⌂", "ws", "w"),
		home + "-other":                home + "-other",
	} {
		if got := displayPath(home, path); got != want {
			t.Errorf("displayPath(%q, %q) = %q, want %q", home, path, got, want)
		}
	}
}

func TestDisplayRef(t *testing.T) {
	for ref, want := range map[string]string{
		"docs/control-and-governance/information-security/contexto-de-la-afp.md": "docs/…/contexto-de-la-afp.md",
		"jots/tasks/2026-12-29.md":                    "jots/tasks/2026-12-29.md",
		"docs/inventario-de-proveedores-de-la-afp.md": "docs/inventario-de-proveedores-de-la-afp.md",
	} {
		if got := displayRef(ref); got != want {
			t.Errorf("displayRef(%q) = %q, want %q", ref, got, want)
		}
	}
}

func TestWriteTable(t *testing.T) {
	at := time.Date(2026, 12, 30, 9, 5, 0, 0, time.UTC)
	var out strings.Builder
	err := writeTable(&out, []event{
		{at, "commit", "main.go", "Cambio"},
		{at, "jot", "jots/nota.md", "Uno\nDos"},
		{at, "local", "a\tb", "M"},
		{at, "commit", "uno.txt", strings.Repeat("á", 50)},
		{at, "commit", "dos.txt", strings.Repeat("á", 51)},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "  Date         Source  File          Details\n" +
		"  30/12 09:05  commit  main.go       Cambio\n" +
		"  30/12 09:05  jot     jots/nota.md  Uno Dos\n" +
		"  30/12 09:05  local   \"a\\tb\"        M\n" +
		"  30/12 09:05  commit  uno.txt       " + strings.Repeat("á", 50) + "\n" +
		"  30/12 09:05  commit  dos.txt       " + strings.Repeat("á", 49) + "…\n"
	if out.String() != want {
		t.Fatalf("tabla inesperada:\n%s", out.String())
	}
}

func TestAuthors(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	var out strings.Builder
	if err := listAuthors(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "No saved email addresses.\n" {
		t.Fatal(out.String())
	}
	if err := addAuthor("sin-correo"); err == nil {
		t.Fatal("aceptó un correo inválido")
	}
	for _, email := range []string{"uno@example.org", "UNO@example.org", "dos+git@example.org"} {
		if err := addAuthor(email); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(filepath.Join(home, ".config", "recap", "authors"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "uno@example.org\ndos+git@example.org\n" {
		t.Fatal(string(data))
	}
	out.Reset()
	if err := listAuthors(&out); err != nil {
		t.Fatal(err)
	}
	if out.String() != string(data) {
		t.Fatal(out.String())
	}
}

func TestDiscoverAuthors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	projects := map[string]*project{
		"uno": {gitName: "Test", gitEmail: "actual@example.org"},
		"dos": {commits: []commit{
			{name: "Test", email: "Actual@example.org"},
			{name: "TEST", email: "anterior@example.org"},
			{name: "Test", email: "pendiente@example.org"},
			{name: "Otra", email: "otra@example.org"},
		}},
	}
	var out strings.Builder
	path, authors, err := readAuthors()
	if err != nil {
		t.Fatal(err)
	}
	authors, err = discoverAuthors(projects, path, authors, strings.NewReader("y\nn\n\n"), &out)
	if err != nil || !slices.Equal(authors, []string{"actual@example.org"}) {
		t.Fatal(authors, err)
	}
	if strings.Contains(out.String(), "otra@example.org") || strings.Count(out.String(), "actual@example.org") != 1 {
		t.Fatal(out.String())
	}
	out.Reset()
	path, authors, err = readAuthors()
	if err != nil {
		t.Fatal(err)
	}
	authors, err = discoverAuthors(projects, path, authors, strings.NewReader("yes\n"), &out)
	if err != nil || !slices.Equal(authors, []string{"actual@example.org", "pendiente@example.org"}) {
		t.Fatal(authors, err, out.String())
	}
}

func TestGitAndJots(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := addAuthor("anterior@example.org"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(-time.Minute).Format(time.RFC3339))
	repo := filepath.Join(home, "repo")
	wt := filepath.Join(home, "otra")
	write(t, filepath.Join(repo, "archivo"), "primera")
	write(t, filepath.Join(repo, "docs", "guía nueva.md"), "guía")
	write(t, filepath.Join(repo, "pendiente"), "original")
	write(t, filepath.Join(repo, "eliminado"), "original")
	write(t, filepath.Join(repo, "ajeno"), "otro")
	write(t, filepath.Join(repo, "anterior"), "antes")
	for _, args := range [][]string{
		{"init", "-b", "main"}, {"config", "user.email", "test@example.org"}, {"config", "user.name", "Test"},
		{"add", "archivo", "docs", "pendiente", "eliminado"}, {"commit", "-m", "propio"},
		{"add", "anterior"}, {"commit", "--author=Test <Anterior@example.org>", "-m", "antes"},
		{"add", "ajeno"}, {"commit", "--author=Otra <otra@example.org>", "-m", "ajeno"},
		{"worktree", "add", "-b", "cambios", wt},
	} {
		if _, err := git(repo, args...); err != nil {
			t.Fatal(args, err)
		}
	}
	write(t, filepath.Join(wt, "archivo"), "segunda")
	write(t, filepath.Join(repo, "pendiente"), "editado")
	if err := os.Remove(filepath.Join(repo, "eliminado")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(repo, "nuevo", "archivo.txt"), "nuevo")
	write(t, filepath.Join(repo, "jots", "tasks", "hoy.md"), "# Tareas\n- [ ] revisar\n- [x] lista")
	old := filepath.Join(repo, "jots", "otra.md")
	write(t, old, "# Vieja")
	if err := os.Chtimes(old, time.Unix(1, 0), time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	r, err := collect(home, now.Add(-time.Hour), now.Add(time.Minute), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range r.Projects {
		for _, e := range p.Events {
			got = append(got, strings.Join([]string{p.Branch, e.Source, e.Ref, e.Text}, " "))
		}
	}
	slices.Sort(got)
	want := []string{
		"cambios local archivo M",
		"main commit anterior antes",
		"main commit archivo propio",
		"main commit docs/guía nueva.md propio",
		"main jot jots/tasks/hoy.md Tareas - [ ] revisar - [x] lista",
		"main local nuevo/archivo.txt ??",
		"main local pendiente M",
	}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
}
