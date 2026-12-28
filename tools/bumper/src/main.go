package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "bump:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println("Run bump from the project root to pull with rebase, update Composer dependencies, commit, push, and release a patch.")
		return nil
	}
	if len(args) != 0 {
		return errors.New("usage: bump [--help]")
	}

	projectDir, err := os.Getwd()
	if err != nil {
		return err
	}
	composer, repoDir, err := detectProject(projectDir)
	if err != nil {
		return err
	}
	release, err := releasePath()
	if err != nil {
		return err
	}
	gitDir, err := gitOutput(repoDir, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return err
	}
	status, err := gitOutput(repoDir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return err
	}
	if status != "" {
		return fmt.Errorf("working tree %q has uncommitted changes:\n%s", repoDir, status)
	}
	if err := runCommand(repoDir, nil, "git", "pull", "--rebase"); err != nil {
		return err
	}
	if err := runCommand(projectDir, nil, composer...); err != nil {
		return err
	}
	status, err = gitOutput(repoDir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return err
	}
	if status == "" {
		fmt.Println("Composer update produced no changes to commit. Continuing with push and release.")
	} else {
		if err := runCommand(repoDir, nil, "git", "add", "--all"); err != nil {
			return err
		}
		if err := runCommand(repoDir, nil, "git", "commit", "-m", "bump"); err != nil {
			return err
		}
	}
	if err := runCommand(repoDir, nil, "git", "push"); err != nil {
		return err
	}

	// Keep the project root for releaser's .env lookup and pin Git to the repository we pushed.
	env := append(os.Environ(), "GIT_DIR="+gitDir, "GIT_WORK_TREE="+repoDir)
	return runCommand(projectDir, env, release, "patch")
}

func detectProject(projectDir string) ([]string, string, error) {
	var composer []string
	var subdir string
	switch {
	case isDirectory(filepath.Join(projectDir, ".dock")):
		composer = []string{"dock", "composer", "update"}
		subdir = "laravel"
	case isRegularFile(filepath.Join(projectDir, "dock")):
		composer = []string{"php", "dock", "composer", "update"}
		subdir = "src"
	case isDirectory(filepath.Join(projectDir, "vendor")):
		composer = []string{"composer", "update", "--ignore-platform-reqs"}
	default:
		return nil, "", fmt.Errorf("no .dock directory, dock file, or vendor directory in %q", projectDir)
	}

	if subdir != "" {
		candidate := filepath.Join(projectDir, subdir)
		if hasGitMarker(candidate) {
			return composer, candidate, nil
		}
	}
	if hasGitMarker(projectDir) {
		return composer, projectDir, nil
	}
	return nil, "", fmt.Errorf("no Git repository found for project %q", projectDir)
}

func hasGitMarker(dir string) bool {
	marker := filepath.Join(dir, ".git")
	return isDirectory(marker) || isRegularFile(marker)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func releasePath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	return exec.LookPath(filepath.Join(filepath.Dir(executable), "release"))
}

func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stderr = os.Stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s in %q: %w", strings.Join(args, " "), dir, err)
	}
	return strings.TrimRight(string(output), "\r\n"), nil
}

func runCommand(dir string, env []string, args ...string) error {
	label := strings.Join(append([]string{filepath.Base(args[0])}, args[1:]...), " ")
	fmt.Printf("%s in %s\n", label, dir)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s in %q: %w", label, dir, err)
	}
	return nil
}
