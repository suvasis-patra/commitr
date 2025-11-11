package commands

import (
	"github.com/spf13/cobra"
)


var RootCmd=&cobra.Command{
	Use: "commitr",
	Short: "AI powered commit message suggester",
	Long: `commitr is an AI-powered CLI tool that analyzes your staged changes and suggests clean,
	 conventional Git commit messages — helping you save time and keep your commits consistent.`,
}

var GenerateCmd=&cobra.Command{
	Use: "generate",
	Short: "outputs suggested commit message",
	Long: `analyzes your staged Git changes and outputs an AI-generated commit message following the Conventional Commits format.
	 Use this to preview or copy the suggested message before committing.`,
}

var CommitCmd=&cobra.Command{
	Use: "commit",
	Short: "commits automatically using AI-generated message",
	Long: `automatically generates a commit message using AI and creates the commit for you. 
	 It's a quick way to skip manual writing while keeping your commit history clean and standardized.`,
}