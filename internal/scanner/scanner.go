package scanner

import (
	"log"
	"os"
	"strings"
)

func Scan(folder string) []string {
	return scanGitFolders([]string{}, folder)
}

func ScanStream(folder string, ch chan<- string) {
	scanGitFoldersStream(folder, ch)
	close(ch)
}

func scanGitFolders(repos []string, folder string) []string {
	folder = strings.TrimSuffix(folder, "/")

	f, err := os.Open(folder)
	if err != nil {
		log.Println(err)
		return repos
	}
	defer f.Close()

	files, err := f.Readdir(-1)
	if err != nil {
		log.Println(err)
		return repos
	}

	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		path := folder + "/" + file.Name()

		if file.Name() == ".git" {
			repos = append(repos, strings.TrimSuffix(path, "/.git"))
			continue
		}

		if file.Name() == "node_modules" || file.Name() == "vendor" {
			continue
		}

		repos = scanGitFolders(repos, path)
	}

	return repos
}

func scanGitFoldersStream(folder string, ch chan<- string) {
	folder = strings.TrimSuffix(folder, "/")

	f, err := os.Open(folder)
	if err != nil {
		log.Println(err)
		return
	}
	defer f.Close()

	files, err := f.Readdir(-1)
	if err != nil {
		log.Println(err)
		return
	}

	for _, file := range files {
		if !file.IsDir() {
			continue
		}
		path := folder + "/" + file.Name()

		if file.Name() == ".git" {
			ch <- strings.TrimSuffix(path, "/.git")
			continue
		}

		if file.Name() == "node_modules" || file.Name() == "vendor" {
			continue
		}

		scanGitFoldersStream(path, ch)
	}
}