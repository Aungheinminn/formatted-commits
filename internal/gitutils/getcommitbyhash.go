package gitutils

import (
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func GetCommitByHash(path string, hash string) string {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return ""
	}
	commit, err := repo.CommitObject(plumbing.NewHash(hash))

	if err != nil {
		fmt.Println("no commit found")
		return ""
	}

	parent, err := commit.Parent(0)
	if err != nil {
		fmt.Println("no parent found")
		return ""
	}

	result, err := parent.Patch(commit)

	if err != nil {
		fmt.Println("no diff found")
		return ""
	}
	// fmt.Println(result.String())
	return result.String()

}
