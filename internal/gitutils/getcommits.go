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
		parent, err := c.Parent(0)
		if err != nil {
			return nil
		}
		result, err := parent.Patch(c)
		if err != nil {
			return nil
		}
		fmt.Println(result.String())
		return nil
	})

	if err != nil {
		fmt.Printf("Error iterating commits: %v\n", err)
	}

}
