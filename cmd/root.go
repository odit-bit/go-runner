package cmd

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/odit-bit/go-runner/executor"
	"github.com/odit-bit/go-runner/pipeline"
	"github.com/spf13/cobra"

	"github.com/go-git/go-git/v5"
)

var definitionFile string

func init() {
	RunCMD.Flags().StringVarP(&definitionFile, "file", "f", "def.yaml", "path to definition file")
}

var RunCMD = cobra.Command{
	Use:  "run git-url",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		gitURL := args[0]
		_ = gitURL
		ctx := cmd.Context()
		tempDir, err := os.MkdirTemp(os.TempDir(), "workdir-runner")
		if err != nil {
			log.Println(err)
			return
		}
		defer func() {
			if err := os.RemoveAll(tempDir); err != nil {
				slog.Error(fmt.Sprintf("failed clean-up workspace: %s", err))
			}
		}()

		// parts := strings.Split(gitURL, "/")
		// repoName := strings.TrimSuffix(parts[len(parts)-1], ".git")

		if err := CloneGit(ctx, gitURL, tempDir); err != nil {
			slog.Error(err.Error())
			return
		}

		exe, err := executor.NewExecutor(tempDir)
		if err != nil {
			slog.Error(err.Error())
			return
		}
		defer exe.Close()

		def, err := pipeline.ParseDef(definitionFile)
		if err != nil {
			slog.Error(err.Error())
			return
		}

		if err := exe.Run(ctx, def); err != nil {
			return
		}
	},
}

func CloneGit(ctx context.Context, gitURL string, targetDir string) error {
	slog.Info("clone repository", "url", gitURL, "target_dir", targetDir)
	_, err := git.PlainCloneContext(ctx, targetDir, false, &git.CloneOptions{
		URL:      gitURL,
		Progress: os.Stdout,
	})
	if err != nil {
		return fmt.Errorf("failed cloning repository: %w", err)
	}
	slog.Info("success cloning repository")
	return nil
}
