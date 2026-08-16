package gitstats

import (
	"time"

	git "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing/object"
)

func CountAllTime(emails []string, repos []string) int {
	identities := buildIdentitySet(emails)
	total := 0
	for _, repo := range repos {
		total += countRepoCommits(identities, repo)
	}
	return total
}

func CountRepoInRange(emails []string, repo string, since, until time.Time) int {
	identities := buildIdentitySet(emails)
	sinceDay := beginningOfDay(since)
	untilDay := beginningOfDay(until)
	return countRepoCommitsInRange(identities, repo, sinceDay, untilDay)
}

func Collect(emails []string, repos []string, since, until time.Time) map[string]int {
	sinceDay := beginningOfDay(since)
	untilDay := beginningOfDay(until)
	identities := buildIdentitySet(emails)
	commits := make(map[string]int)

	for _, repo := range repos {
		fillRepoCommits(identities, repo, commits, sinceDay, untilDay)
	}

	return commits
}

func fillRepoCommits(identities map[string]struct{}, path string, commits map[string]int, since, until time.Time) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return
	}

	ref, err := repo.Head()
	if err != nil {
		return
	}

	iter, err := repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return
	}

	iter.ForEach(func(c *object.Commit) error {
		if _, ok := identities[c.Author.Email]; !ok {
			return nil
		}

		day := beginningOfDay(c.Author.When.In(since.Location()))
		if day.Before(since) || day.After(until) {
			return nil
		}
		commits[dateKey(day)]++

		return nil
	})
}

func countRepoCommitsInRange(identities map[string]struct{}, path string, since, until time.Time) int {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return 0
	}

	ref, err := repo.Head()
	if err != nil {
		return 0
	}

	iter, err := repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return 0
	}

	total := 0
	iter.ForEach(func(c *object.Commit) error {
		if _, ok := identities[c.Author.Email]; !ok {
			return nil
		}
		day := beginningOfDay(c.Author.When.In(since.Location()))
		if day.Before(since) || day.After(until) {
			return nil
		}
		total++
		return nil
	})

	return total
}

func countRepoCommits(identities map[string]struct{}, path string) int {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return 0
	}

	ref, err := repo.Head()
	if err != nil {
		return 0
	}

	iter, err := repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return 0
	}

	total := 0
	iter.ForEach(func(c *object.Commit) error {
		if _, ok := identities[c.Author.Email]; ok {
			total++
		}
		return nil
	})

	return total
}

func beginningOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func dateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

func buildIdentitySet(emails []string) map[string]struct{} {
	set := make(map[string]struct{}, len(emails))
	for _, email := range emails {
		if email == "" {
			continue
		}
		set[email] = struct{}{}
	}
	return set
}
