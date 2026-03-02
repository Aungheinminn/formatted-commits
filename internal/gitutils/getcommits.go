package gitutils

import (
	"fmt"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func GetCommits(path string) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return
	}

	ref, _ := repo.Head()
	cIter, _ := repo.Log(&git.LogOptions{From: ref.Hash()})

	err = cIter.ForEach(func(c *object.Commit) error {
		fmt.Println(c)
		return nil
	})

	if err != nil {

		fmt.Printf("Error iterating commits: %v\n", err)
	}

}
