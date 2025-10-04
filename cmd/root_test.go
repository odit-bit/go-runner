package cmd_test

import (
	"log"
	"os"
	"strings"
	"testing"

	"github.com/odit-bit/go-runner/cmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_clone(t *testing.T) {
	dir, err := os.MkdirTemp(os.TempDir(), "workdir-runner")
	if err != nil {
		log.Println(err)
		return
	}
	testGIT := "https://github.com/odit-bit/jagatai"
	defer os.RemoveAll(dir)

	err = cmd.CloneGit(t.Context(), testGIT, dir)
	require.ErrorIs(t, err, nil)
}

func Test_get_repo_name(t *testing.T) {
	gitURl := "https://github.com/odit-bit/jagatai.git"

	parts := strings.Split(gitURl, "/")
	repoName := strings.TrimSuffix(parts[len(parts)-1], ".git")

	assert.Equal(t, "jagatai", repoName)
}
