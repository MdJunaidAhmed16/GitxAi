/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/MdJunaidAhmed16/git-ai/ai"
	"github.com/MdJunaidAhmed16/git-ai/utils"
	"github.com/spf13/cobra"
)

var commitCmd = &cobra.Command{
	Use:   "commit",
	Short: "Generates a semantic commit message for staged changes.",
	Run: func(cmd *cobra.Command, args []string) {
		stagedDiff, err := utils.RunGitCommand("diff", "--staged")

		if err != nil {
			fmt.Printf("Error running Git command : %v\n", err)
			os.Exit(1)
		}

		if stagedDiff == "" {
			fmt.Println("No staged changes to commit.")
			fmt.Println("Try running 'git add <files>' first.")
			return
		}

		fmt.Println("Cooking your changes into meaningful message")

		client, err := ai.NewClient()

		if err != nil {
			fmt.Printf("Error creating AI client : %v\n", err)
			os.Exit(1)
		}

		prompt := fmt.Sprintf(`
Analyze the following 'git diff --staged' output and generate a concise, 
semantic commit message in the Conventional Commit style.

The message should have a one-line subject and an optional body.
The subject should be 72 characters or less.
Format: <type>(<scope>): <subject>

Examples:
feat(api): add new user registration endpoint
fix(parser): correct handling of empty strings
docs(readme): update installation instructions

Diff:
---
%s
---
`, stagedDiff)
		fmt.Println("Generating commit message... (this may take a moment)")

		// 4. Call the AI
		commitMessage, err := client.Generate(prompt)
		if err != nil {
			fmt.Printf("Error during AI generation: %v\n", err)
			os.Exit(1)
		}

		// 5. Print the result
		fmt.Println("\n--- 🤖 Suggested Commit Message ---")
		fmt.Println(commitMessage)
	},
}

func init() {
	rootCmd.AddCommand(commitCmd)

	// Add flags here if needed (e.g., --interactive, --all)
	// commitCmd.Flags().BoolP("all", "a", false, "Automatically stage all modified/deleted files")
}
