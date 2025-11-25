package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/suvasis-patra/commitr/internal/types"
	"google.golang.org/genai"
)

var (
	titleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00BFFF")). // bright cyan
		Bold(true).
		Padding(0, 1)

	dividerStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555555"))

	sectionTitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFD700")).
		Bold(true).
		Padding(0, 1).
		MarginTop(1)

	messageStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 2).
		Bold(true)

	detailsStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#AAAAAA")).
		Padding(0, 2).
		Width(70)
)

func CommitMsg(prompt string)(string,error) {
	ctx := context.Background()
	client,err:=genai.NewClient(ctx,&genai.ClientConfig{
		APIKey: os.Getenv("GOOGLE_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err!=nil{
		return "",err
	}
	config:=&genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseJsonSchema: map[string]any{
			"type":"object",
			"properties":map[string]any{
				"commit_message":map[string]any{
					"type":"string",
					"description":"commit message for the staged changes",
				},
				"commit_details":map[string]any{
					"type":"string",
					"description":"a short description about the commit message",
				},
			},
			"required":[]string{"commit_message","commit_details"},
		},
	}
	result,llmErr:=client.Models.GenerateContent(ctx,"gemini-2.5-flash",genai.Text(prompt),config)
	if llmErr!=nil{
		fmt.Println(errorStyle.Render("Failed to generate commit message"))
		return "",llmErr
	}

	jsonStr:=result.Text()

	var llmResp types.LlmResponse
	if jsonErr:=json.Unmarshal([]byte(jsonStr),&llmResp); jsonErr!=nil{
		fmt.Println(errorStyle.Render("❌ Failed to parse JSON response"))
		fmt.Println(err)
		fmt.Println("Raw response:\n", jsonStr)
		return "",jsonErr
	}
	formatResponse(llmResp)
	return llmResp.CommitMsg,nil
}

func formatResponse(res types.LlmResponse) {
	header := titleStyle.Render("💡 Suggested Commit Message")
	divider := dividerStyle.Render("------------------------------------------")
	commitTitle := sectionTitleStyle.Render("💬 Commit Message:")
	descriptionTitle := sectionTitleStyle.Render("📝 Description:")

	fmt.Println()
	fmt.Println(header)
	fmt.Println(divider)
	fmt.Println(commitTitle)
	fmt.Println(messageStyle.Render(res.CommitMsg))
	fmt.Printf("%s \n\n",descriptionTitle)
	fmt.Println(detailsStyle.Render(res.CommitDetails))
	fmt.Println(divider)
}
