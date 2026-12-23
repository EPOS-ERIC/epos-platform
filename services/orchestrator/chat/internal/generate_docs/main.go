package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path"
	"strings"
)

func main() {
	log.SetFlags(0)
	// Paths are relative to the repository root. Directories include Markdown recursively.
	sources := []string{
		"docs/docusaurus/docs/documentation/guides/backoffice-user-guide.md",
		"docs/docusaurus/docs/documentation/guides/backoffice",
		"docs/docusaurus/docs/documentation/system-reference/data-formats",
	}
	if err := generate(os.DirFS("../../.."), sources); err != nil {
		log.Fatal(err)
	}
}

func generate(repo fs.FS, sources []string) error {
	if len(sources) == 0 {
		return fmt.Errorf("provide at least one repository-relative file or directory")
	}

	var bundle strings.Builder
	included := make(map[string]bool)
	for _, source := range sources {
		files, err := sourceFiles(repo, path.Clean(source))
		if err != nil {
			return err
		}
		for _, file := range files {
			if included[file] {
				continue
			}
			content, err := fs.ReadFile(repo, file)
			if err != nil {
				return err
			}
			fmt.Fprintf(&bundle, "## Source: %s\n\n%s\n\n", file, strings.TrimSpace(string(content)))
			included[file] = true
		}
	}

	return os.WriteFile("backoffice_docs.md", []byte(bundle.String()), 0o644)
}

func sourceFiles(repo fs.FS, source string) ([]string, error) {
	info, err := fs.Stat(repo, source)
	if err != nil {
		return nil, err
	}
	if info.Mode().IsRegular() {
		return []string{source}, nil
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a regular file or directory", source)
	}

	var files []string
	err = fs.WalkDir(repo, source, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := strings.ToLower(path.Ext(file))
		if entry.Type().IsRegular() && (ext == ".md" || ext == ".mdx") {
			files = append(files, file)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Markdown files under %s", source)
	}
	return files, nil
}
