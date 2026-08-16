package store

import (
	"bufio"
	"log"
	"os"
	"os/user"
	"path/filepath"
)


func filePath() string {
	usr, err := user.Current()
	if err != nil {
		log.Fatal(err)
	}

	return filepath.Join(usr.HomeDir, ".heatgit")
}

func Read() []string {
	path := filePath()

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}
		}
		log.Fatal(err)
	}
	defer file.Close()

	var repos []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		repos = append(repos, scanner.Text())
	}

	return repos
}

func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return  true
		}
	}
	return  false
}

func Add(newRepos []string) {
	path := filePath()

	existing := Read()

	for _, repo := range newRepos {
		if !contains(existing, repo) {
			existing = append(existing, repo)
		}
	}

	file, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	for _, repo := range existing {
		file.WriteString(repo + "\n")
	}
}