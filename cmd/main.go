package main

import (
	"fmt"
	"log"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
	"github.com/suvasis-patra/commitr/internal/commands"
	"github.com/suvasis-patra/commitr/internal/utils"
)

var(
	infoStyle=lipgloss.NewStyle().Bold(true).Background(lipgloss.ANSIColor(11))
)


func init(){
	commands.RootCmd.AddCommand(commands.GenerateCmd,commands.CommitCmd)
}

func main() {
	err:=godotenv.Load()
	if err!=nil{
		log.Fatal(infoStyle.Render("failed to load API key from .env variables"))
		return
	}
	isGitFileExist:=utils.CheckGitFile()
	if !isGitFileExist{
		fmt.Println(infoStyle.Render("add a .git file to track changes"))
		utils.AddGitFile()
		return
	}
	if err := commands.RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}