package main

import (
	"fmt"

	"github.com/suvasis-patra/commitr/internal/utils"
)

func main() {
	isGitFileExist:=utils.CheckGitFile()
	if !isGitFileExist{
		fmt.Println("add a .git file to track changes")
	}
}