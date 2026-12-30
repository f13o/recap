package main

import (
	"bufio"
	"fmt"
	"io"
	"net/mail"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func readAuthors() (string, []string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", nil, err
		}
		dir = filepath.Join(home, ".config")
	}
	path := filepath.Join(dir, "recap", "authors")
	authors, err := readEmails(path)
	return path, authors, err
}

func readEmails(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return strings.Fields(string(data)), nil
}

func writeEmails(path string, emails []string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(emails, "\n")+"\n"), 0600)
}

func listAuthors(out io.Writer) error {
	_, authors, err := readAuthors()
	if err != nil {
		return err
	}
	list := strings.Join(authors, "\n")
	if list == "" {
		list = "No saved email addresses."
	}
	_, err = fmt.Fprintln(out, list)
	return err
}

func hasAuthor(authors []string, email string) bool {
	for _, author := range authors {
		if strings.EqualFold(author, email) {
			return true
		}
	}
	return false
}

func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func addAuthor(email string) error {
	email = strings.TrimSpace(email)
	if !validEmail(email) {
		return fmt.Errorf("invalid email address: %s", email)
	}
	path, authors, err := readAuthors()
	if err != nil {
		return err
	}
	if hasAuthor(authors, email) {
		fmt.Println("Email already saved:", email)
		return nil
	}
	if err := writeEmails(path, append(authors, email)); err != nil {
		return err
	}
	fmt.Println("Email added:", email)
	return nil
}

func discoverAuthors(projects map[string]*project, path string, authors []string, in io.Reader, out io.Writer) ([]string, error) {
	ignoredPath := filepath.Join(filepath.Dir(path), "ignored-authors")
	ignored, err := readEmails(ignoredPath)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	candidates := map[string]string{}
	for _, p := range projects {
		names[strings.ToLower(p.gitName)] = true
		if p.gitEmail != "" {
			candidates[strings.ToLower(p.gitEmail)] = "Git config"
		}
		for _, c := range p.commits {
			if strings.EqualFold(c.email, p.gitEmail) || hasAuthor(authors, c.email) {
				names[strings.ToLower(c.name)] = true
			}
		}
	}
	for _, p := range projects {
		for _, c := range p.commits {
			email := strings.ToLower(c.email)
			if c.name != "" && names[strings.ToLower(c.name)] && candidates[email] == "" {
				candidates[email] = fmt.Sprintf("commit by %q", c.name)
			}
		}
	}
	var emails []string
	for email := range candidates {
		if validEmail(email) && !hasAuthor(authors, email) && !hasAuthor(ignored, email) {
			emails = append(emails, email)
		}
	}
	slices.Sort(emails)
	scanner := bufio.NewScanner(in)
	for _, email := range emails {
		fmt.Fprintf(out, "Use %s (%s) for all projects? [y: save, n: ignore, Enter: ask later] ", email, candidates[email])
		if !scanner.Scan() {
			return authors, scanner.Err()
		}
		switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
		case "y", "yes":
			authors = append(authors, email)
			err = writeEmails(path, authors)
		case "n", "no":
			ignored = append(ignored, email)
			err = writeEmails(ignoredPath, ignored)
		}
		if err != nil {
			return nil, err
		}
	}
	return authors, nil
}
