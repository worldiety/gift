package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// splitRef splits example.com/app/cmd/app@branch into the package and the
// branch, which is empty without one.
func splitRef(ref string) (pkg, branch string) {
	pkg, branch, _ = strings.Cut(ref, "@")
	return strings.TrimSuffix(pkg, "/"), branch
}

// checkPackage rejects what is not the path of a remote package.
func checkPackage(pkg string) error {
	first, _, _ := strings.Cut(pkg, "/")
	if pkg == "" || !strings.Contains(first, ".") || strings.Contains(pkg, "..") || strings.ContainsAny(pkg, " \t\\:") {
		return fmt.Errorf("%q is not the path of a package, such as github.com/owner/app/cmd/app", pkg)
	}
	return nil
}

// repository is where a package lives: the address git clones and the
// directory of the package in it.
type repository struct {
	url, dir string
}

// resolve finds the repository of a package as the go command does: by the
// rule for github.com, or by asking the host with ?go-get=1 for its
// go-import tag, which covers GitLab and the vanity paths of the rest.
func resolve(ctx context.Context, pkg string) (repository, error) {
	if err := checkPackage(pkg); err != nil {
		return repository{}, err
	}
	if parts := strings.Split(pkg, "/"); parts[0] == "github.com" {
		if len(parts) < 3 {
			return repository{}, fmt.Errorf("%s is not in a repository", pkg)
		}
		return repository{
			url: "https://" + strings.Join(parts[:3], "/") + ".git",
			dir: strings.Join(parts[3:], "/"),
		}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+pkg+"?go-get=1", nil)
	if err != nil {
		return repository{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return repository{}, fmt.Errorf("finding the repository of %s: %w", pkg, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return repository{}, err
	}
	return repositoryOf(pkg, string(body))
}

var (
	metaTag = regexp.MustCompile(`(?is)<meta\s[^>]*>`)
	attr    = regexp.MustCompile(`(?is)([a-z-]+)\s*=\s*("[^"]*"|'[^']*')`)
)

// repositoryOf reads the go-import tags of a page and returns the git
// repository whose prefix the package has.
func repositoryOf(pkg, page string) (repository, error) {
	for _, tag := range metaTag.FindAllString(page, -1) {
		attrs := map[string]string{}
		for _, m := range attr.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = strings.Trim(m[2], `"'`)
		}
		if attrs["name"] != "go-import" {
			continue
		}
		f := strings.Fields(attrs["content"])
		if len(f) != 3 || (pkg != f[0] && !strings.HasPrefix(pkg, f[0]+"/")) {
			continue
		}
		if f[1] != "git" {
			return repository{}, fmt.Errorf("%s is in a %s repository; only git is supported", pkg, f[1])
		}
		return repository{url: f[2], dir: strings.TrimPrefix(strings.TrimPrefix(pkg, f[0]), "/")}, nil
	}
	return repository{}, fmt.Errorf("no repository found for %s; name it with -repo", pkg)
}
