package utils

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var(
	questionStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(8))
	errorStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(1))
	successStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(10))
	helpStyle=lipgloss.NewStyle().Foreground(lipgloss.ANSIColor(8))
)

func CheckGitFile()bool {
	dir,err:=os.Getwd()
	if err!=nil{
		log.Fatal("failed to reach current directory")
	}
	gitFilePath:=filepath.Join(dir,".git")
	_,fileErr:=os.Stat(gitFilePath)
	if errors.Is(fileErr,os.ErrNotExist){
		return false
	}
	if fileErr!=nil{
		fmt.Printf("error checking file %s: %v",gitFilePath,fileErr)
		return false
	}
	return true
}

func ExecuteGitCommands(command string)([]byte,error){
	cmd:=exec.Command("git",strings.Split(command, " ")[0:]...)

	output,err:=cmd.CombinedOutput()

	if err!=nil{
		if exitErr,ok:=err.(*exec.ExitError);ok{
			fmt.Println(errorStyle.Render(fmt.Sprintf("git %s command failed with exit code %d",command,exitErr.ExitCode())))
		}else{
			fmt.Println(errorStyle.Render(fmt.Sprintf("failed to execute command git %s",command)))
		}
		return nil,err
	}
	return output,nil
}

func ExecuteGitCommit(commitMsg string)([]byte,error){
	cmd:=exec.Command("git","commit","-m",commitMsg)
	output,err:=cmd.CombinedOutput()
	if err!=nil{
		if exitErr,ok:=err.(*exec.ExitError);ok{
			fmt.Println(errorStyle.Render(fmt.Sprintf("git commit -m %s command failed with exit code %d",commitMsg,exitErr.ExitCode())))
		}else{
			fmt.Println(errorStyle.Render(fmt.Sprintf("failed to execute command git commit -m %s",commitMsg)))
		}
		return nil,err
	}
	return output,nil
}

func AddGitFile()error{
	var addGit string
	fmt.Print(questionStyle.Render("Do you want to add a git file?(y/n)"))
	fmt.Scanln(&addGit)
	if strings.TrimSpace(strings.ToLower(addGit))=="y"{
		cmd:=exec.Command("git","init")
		_,err:=cmd.CombinedOutput()
		if err!=nil{
			var execError *exec.Error
			if errors.As(err,&execError){
				fmt.Print(errorStyle.Render("❌ Git is not installed or not found in PATH"))
				return err
			}
			var exitError *exec.ExitError
			if errors.As(err,&exitError){
				fmt.Printf(errorStyle.Render("❌ 'git init' failed with exit code %d\n"), exitError.ExitCode())
				return err
			}
			fmt.Println(errorStyle.Render("❌ Failed to execute 'git init': " + err.Error()))
			return err
		}
		fmt.Println(successStyle.Render("✅ Git repository initialized successfully!"))
		fmt.Println(helpStyle.Render("Now add the changes with git add <file> to commit"))
		return nil
	}
	if strings.TrimSpace(strings.ToLower(addGit))=="n"{
		return nil
	}
	return fmt.Errorf("unexpected key pressed")
}