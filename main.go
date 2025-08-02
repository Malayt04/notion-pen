package main

import (
	"context"
	"fmt"
	"mime"
	"os"
	"path/filepath"

	"google.golang.org/genai"
)

func main() {
	args := os.Args

	if len(args) <= 1 {
		fmt.Println("No file specified")
		os.Exit(1)
	}

	filePath := args[1]
	fmt.Println("File path:", filePath)

	byte, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1)
	}

	ext := filepath.Ext(filePath)

	mimeType := mime.TypeByExtension(ext)

	if mimeType == "" {
		fmt.Println("Could not determine MIME type")
	} else {
		fmt.Println("MIME type:", mimeType)
	}

	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: "",	
	})

	if err != nil {
		fmt.Println("Error creating client:", err)
		os.Exit(1)
	}

	parts := []*genai.Part{
		genai.NewPartFromBytes(byte, mimeType),
		genai.NewPartFromText("This is a handwritten notes, I want you to convert it into markdown format so that I can store this in my computer, generate markdown of this file with proper heading and what content is written in the file"),
	}

	contents := []*genai.Content{
		genai.NewContentFromParts(parts, genai.RoleUser),
	}

	result, _ := client.Models.GenerateContent(
		ctx,
		"gemini-2.5-flash",
		contents,
		nil,
	)

	fmt.Println(result.Text())
}
