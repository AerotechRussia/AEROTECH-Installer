package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"sync"

	"github.com/google/go-github/v39/github"
	"golang.org/x/oauth2"
)

func main() {
	token := flag.String("token", "", "GitHub personal access token")
	flag.Parse()

	if *token == "" {
		log.Fatal("GitHub token is required. Use the -token flag.")
	}

	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: *token},
	)
	tc := oauth2.NewClient(ctx, ts)

	client := github.NewClient(tc)

	opt := &github.RepositoryListByOrgOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}

	var allRepos []*github.Repository
	for {
		repos, resp, err := client.Repositories.ListByOrg(ctx, "AEROTECHRUSSIA", opt)
		if err != nil {
			log.Fatalf("Error fetching repositories: %v", err)
		}
		allRepos = append(allRepos, repos...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	var wg sync.WaitGroup
	for _, repo := range allRepos {
		wg.Add(1)
		go func(repo *github.Repository) {
			defer wg.Done()
			fmt.Printf("Cloning %s...\n", *repo.FullName)
			cmd := exec.Command("git", "clone", *repo.SSHURL)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err := cmd.Run()
			if err != nil {
				fmt.Printf("Failed to clone %s: %v\n", *repo.FullName, err)
			} else {
				fmt.Printf("Successfully cloned %s\n", *repo.FullName)
			}
		}(repo)
	}

	wg.Wait()
	fmt.Println("All repositories cloned.")
}
