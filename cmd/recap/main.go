package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"
)

type event struct {
	At     time.Time `json:"at"`
	Source string    `json:"source"`
	Ref    string    `json:"ref"`
	Text   string    `json:"text"`
}

type project struct {
	gitName, gitEmail string
	commits           []commit
	Path              string  `json:"path"`
	Branch            string  `json:"branch,omitempty"`
	Events            []event `json:"events"`
}

type report struct {
	Since    time.Time  `json:"since"`
	Until    time.Time  `json:"until"`
	Projects []*project `json:"projects"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "recap:", err)
		os.Exit(1)
	}
}

func run() error {
	days := flag.Int("days", 7, "number of calendar days, including today")
	raw := flag.Bool("json", false, "print all matching files as JSON")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: recap [-days N] [--json] [directory]")
		fmt.Fprintln(os.Stderr, "       recap author add <email>")
		fmt.Fprintln(os.Stderr, "       recap author list")
		fmt.Fprintf(os.Stderr, "  -days N  %s (default %s)\n", flag.Lookup("days").Usage, flag.Lookup("days").DefValue)
		fmt.Fprintf(os.Stderr, "  --json   %s\n", flag.Lookup("json").Usage)
	}
	flag.Parse()
	if flag.Arg(0) == "author" {
		switch {
		case flag.NFlag() == 0 && flag.NArg() == 2 && flag.Arg(1) == "list":
			return listAuthors(os.Stdout)
		case flag.NFlag() == 0 && flag.NArg() == 3 && flag.Arg(1) == "add":
			return addAuthor(flag.Arg(2))
		default:
			return fmt.Errorf("usage: recap author add <email> | recap author list")
		}
	}
	if flag.NArg() > 1 || *days < 1 {
		flag.Usage()
		return fmt.Errorf("invalid arguments")
	}
	dir := "."
	if flag.NArg() == 1 {
		dir = flag.Arg(0)
	}
	now := time.Now()
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1-*days)
	var input io.Reader
	if !*raw && terminal(os.Stdin) && terminal(os.Stdout) && terminal(os.Stderr) {
		input = os.Stdin
	}
	result, err := collect(dir, since, now, input)
	if err != nil {
		return err
	}
	if *raw {
		return json.NewEncoder(os.Stdout).Encode(result)
	}
	if len(result.Projects) == 0 {
		fmt.Println("No activity in this period.")
		return nil
	}
	fmt.Printf("%s — %s · Active projects: %d\n", since.Format(time.DateOnly), now.Format(time.DateOnly), len(result.Projects))
	home, _ := os.UserHomeDir()
	for _, p := range result.Projects {
		fmt.Printf("\n%s", displayPath(home, p.Path))
		if p.Branch != "" {
			fmt.Printf(" (%s)", p.Branch)
		}
		fmt.Println()
		if err := writeTable(os.Stdout, p.Events[:min(5, len(p.Events))]); err != nil {
			return err
		}
		if n := len(p.Events) - 5; n > 0 {
			fmt.Printf("  … %d more with --json\n", n)
		}
	}
	return nil
}

func terminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func displayPath(home, path string) string {
	rel, err := filepath.Rel(home, path)
	if err != nil || !filepath.IsLocal(rel) {
		return path
	}
	return filepath.Join("⌂", rel)
}

func displayRef(ref string) string {
	if utf8.RuneCountInString(ref) > 40 {
		parts := strings.Split(filepath.ToSlash(ref), "/")
		if len(parts) > 2 {
			ref = parts[0] + "/…/" + parts[len(parts)-1]
		}
	}
	if strings.ContainsAny(ref, "\t\n\r\v\f") {
		return strconv.Quote(ref)
	}
	return ref
}

func writeTable(out io.Writer, events []event) error {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "  Date\tSource\tFile\tDetails")
	for _, e := range events {
		detail := strings.Join(strings.Fields(e.Text), " ")
		if utf8.RuneCountInString(detail) > 50 {
			detail = fmt.Sprintf("%.49s…", detail)
		}
		fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n", e.At.Format("02/01 15:04"), e.Source, displayRef(e.Ref), detail)
	}
	return w.Flush()
}

func short(s string, n int) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return string(r)
}

func (r *report) add(p *project, e event) {
	if e.At.Before(r.Since) || e.At.After(r.Until) {
		return
	}
	e.At = e.At.In(r.Since.Location())
	p.Events = append(p.Events, e)
}

func (r *report) sort() {
	for _, p := range r.Projects {
		latest := make(map[string]event)
		for _, e := range p.Events {
			if prev, ok := latest[e.Ref]; !ok || e.At.After(prev.At) {
				latest[e.Ref] = e
			}
		}
		p.Events = p.Events[:0]
		for _, e := range latest {
			p.Events = append(p.Events, e)
		}
		slices.SortFunc(p.Events, func(a, b event) int {
			if c := b.At.Compare(a.At); c != 0 {
				return c
			}
			return strings.Compare(a.Ref, b.Ref)
		})
	}
	slices.SortFunc(r.Projects, func(a, b *project) int {
		if c := b.Events[0].At.Compare(a.Events[0].At); c != 0 {
			return c
		}
		return strings.Compare(a.Path, b.Path)
	})
}
