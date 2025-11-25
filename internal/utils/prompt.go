package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func CommitGenerationPrompt(results []string) string{
	propmt := fmt.Sprintf(`
You are an AI that writes conventional and meaningful Git commit messages.

Here is the current Git context:

Branch: %s

Last Commit Message:
%s

Changed Files:
%s

Change Summary (insertions/deletions):
%s

Detailed Diff:
%s

Your task:
Write a concise, conventional commit message describing these staged changes.
`,
	results[3], // branch name
	results[4], // last commit
	results[2], // changed files
	results[1], // summary
	results[0], // diff
)
return propmt
}

func PromptInlineEdit(defaultMsg string)string{
	reader:=bufio.NewReader(os.Stdin)
	fmt.Println("\n✏️  Enter your commit message (press Enter to keep the suggestion):")
	fmt.Printf("Suggested: %s\n> ", defaultMsg)

	newMsg,_:=reader.ReadString('\n')
	newMsg=strings.TrimSpace(newMsg)
	if newMsg==""{
		return defaultMsg
	}
	return newMsg
}