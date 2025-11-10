package utils

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func CheckGitFile()bool {
	dir,err:=os.Getwd()
	if err!=nil{
		log.Fatal("failed to reach current directory")
	}
	gitFilePath:=filepath.Join(dir,".git")
	info,fileErr:=os.Stat(gitFilePath)
	if errors.Is(fileErr,os.ErrNotExist){
		return false
	}
	if fileErr!=nil{
		fmt.Printf("error checking file %s: %v",gitFilePath,fileErr)
		return false
	}
	return !info.IsDir()
}