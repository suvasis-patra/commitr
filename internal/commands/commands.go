package commands

import (
	"fmt"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/suvasis-patra/commitr/internal/utils"
)

	
var(
	successStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(10))
      questionStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(8))
	errorStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(1))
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
	Run: GenerateCommitMsg, 
	 
}

var CommitCmd=&cobra.Command{
	Use: "commit",
	Short: "commits automatically using AI-generated message",
	Long: `automatically generates a commit message using AI and creates the commit for you. 
	 It's a quick way to skip manual writing while keeping your commit history clean and standardized.`,
}

func GenerateCommitMsg(cmd *cobra.Command,args []string){
	var wait sync.WaitGroup
	cmdArgs:=[]string{"diff --cached","diff --cached --stat","diff --cached --name-only","rev-parse --abbrev-ref HEAD","log -1 --pretty=%B"}
	results:=make([]string,len(cmdArgs))
	for idx,cmd:=range cmdArgs{
		wait.Add(1)
		go func (idx int,cmd string)  {
			defer wait.Done()
			output,err:=utils.ExecuteGitCommands(cmd)
			if err!=nil{
				results[idx]=""
			}
			results[idx]=string(output)
		}(idx,cmd)
	}
	wait.Wait()
	prompt:=utils.CommitGenerationPrompt(results)
	msg,err:=utils.CommitMsg(prompt)
	if err!=nil{
		fmt.Println(errorStyle.Render("failed to suggest a commit message"))
		return
	}
	commit(msg)
}

func commit(msg string){
	var wantToCommit string
	fmt.Print(questionStyle.Render("> Proceed with this commit? (y/n/edit) "))
	fmt.Scanln(&wantToCommit)
	switch (strings.TrimSpace(strings.ToLower(wantToCommit))){
	case "y":
		_,err:=utils.ExecuteGitCommit(msg)
		if err==nil{
			fmt.Println(successStyle.Render("\n✅ Commit created successfully!"))
		}
	case "n":
		break
	case "edit":
		newCommitMsg:=utils.PromptInlineEdit(msg)
		_,err:=utils.ExecuteGitCommit(newCommitMsg)
		if err==nil{
			fmt.Println(successStyle.Render("✅ Commit created successfully!"))
		}		
	}
}

