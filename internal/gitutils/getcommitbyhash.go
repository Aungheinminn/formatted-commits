package gitutils

import (
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func GetCommitByHash(path string, hash string) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return
	}
	commit, err := repo.CommitObject(plumbing.NewHash(hash))

	if err != nil {
		fmt.Println("no commit found")
	}

	result, err := commit.Patch(commit)

	if err != nil {
		fmt.Println("no diff found")
	}
	fmt.Println(result.String())

}
