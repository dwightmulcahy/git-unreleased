package github

import (
	"context"
	"fmt"
	"strings"
)

type Repository struct {
	Name string `json:"name"`
	FullName string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Archived bool `json:"archived"`
	Fork bool `json:"fork"`
	Owner struct {
		Login string `json:"login"`
	} `json:"owner"`
}

// Repositories resolves the authenticated owner when none is supplied and
// enumerates owned repositories, retaining API order across pages.
func (c Client) Repositories(ctx context.Context, owner string) ([]Repository, error) {
	if owner == "" {
		var user struct { Login string `json:"login"` }
		if err := c.API(ctx, "user", false, &user); err != nil {
			return nil, err
		}
		if user.Login == "" {
			return nil, fmt.Errorf("missing authenticated login")
		}
		owner = user.Login
	}
	var pages [][]Repository
	if err := c.API(ctx, "user/repos?affiliation=owner&per_page=100", true, &pages); err != nil {
		return nil, err
	}
	repos := make([]Repository, 0)
	for _, page := range pages {
		for _, repo := range page {
			if strings.EqualFold(repo.Owner.Login, owner) {
				repos = append(repos, repo)
			}
		}
	}
	return repos, nil
}
