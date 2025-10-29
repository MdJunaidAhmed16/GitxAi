package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	// Import our new local packages
	"github.com/MdJunaidAhmed16/git-ai/ai"
	"github.com/MdJunaidAhmed16/git-ai/utils"
)

// summaryCmd represents the summary command
var summaryCmd = &cobra.Command{
	Use:   "summary",
	Short: "Summarizes recent commits or diffs in a human-readable format.",
	Long: `Analyzes the Git history and provides a summary of changes.
Can be scoped by date, branch, or to just the staged diff.`,
	Run: func(cmd *cobra.Command, args []string) {
		// 1. Get flags
		since, _ := cmd.Flags().GetString("since")
		useDiff, _ := cmd.Flags().GetBool("diff")
		// branch, _ := cmd.Flags().GetString("branch") // We'll use this in the 'pr' command

		var gitOutput string
		var promptPrefix string
		var err error

		// 2. Run the correct Git command
		if useDiff {
			// Get staged changes
			promptPrefix = "Analyze and summarize the following 'git diff --staged' output, explaining the key changes in human-readable terms:"
			gitOutput, err = utils.RunGitCommand("diff", "--staged")
		} else {
			// Get commit log
			promptPrefix = "Analyze and summarize the following 'git log' output into a human-readable changelog:"
			gitArgs := []string{"log", "--pretty=medium"}
			if since != "" {
				gitArgs = append(gitArgs, "--since="+since)
			} else {
				gitArgs = append(gitArgs, "-n", "10") // Default to last 10 commits
			}
			gitOutput, err = utils.RunGitCommand(gitArgs...)
		}

		if err != nil {
			fmt.Printf("Error running Git command: %v\n", err)
			os.Exit(1)
		}

		if gitOutput == "" {
			if useDiff {
				fmt.Println("No staged changes to summarize.")
			} else {
				fmt.Println("No commits found to summarize.")
			}
			return
		}

		// 3. Create the AI client
		// This will read your config and get the Gemini client
		fmt.Println("Connecting to AI... 🧠")
		client, err := ai.NewClient()
		if err != nil {
			fmt.Printf("Error creating AI client: %v\n", err)
			os.Exit(1)
		}

		// 4. Build the final prompt
		finalPrompt := fmt.Sprintf("%s\n\n```\n%s\n```", promptPrefix, gitOutput)

		fmt.Println("Generating summary... (this may take a moment)")

		// 5. Call the AI
		summary, err := client.Generate(finalPrompt)
		if err != nil {
			fmt.Printf("Error during AI generation: %v\n", err)
			os.Exit(1)
		}

		// 6. Print the result
		fmt.Println("\n--- 🤖 AI Summary ---")
		fmt.Println(summary)
	},
}

func init() {
	rootCmd.AddCommand(summaryCmd)

	summaryCmd.Flags().String("since", "", "Summarize commits since this date (e.g., '1 week ago')")
	summaryCmd.Flags().String("branch", "", "Summarize commits on this branch (Note: better used with 'pr' command)")
	summaryCmd.Flags().Bool("diff", false, "Summarize staged changes (git diff --staged) instead of commit log")
}
