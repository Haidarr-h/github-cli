package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/spf13/cobra"
)

type GithubEvent struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
}

var rootCmd = &cobra.Command{
	Use:   "git-cli",
	Short: "A cli to fetch github activity",
}

var activityCmd = &cobra.Command{
	Use:   "activity [username]",
	Short: "fetch public events for a github user",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]

		url := fmt.Sprintf("https://api.github.com/users/%s/events/public", username)

		res, err := http.Get(url)
		if err != nil {
			fmt.Println("error: ", err)
		}

		defer res.Body.Close()

		var GithubEvents []GithubEvent

		json.NewDecoder(res.Body).Decode(&GithubEvents)

		for _, event := range GithubEvents {
			fmt.Printf("%-30s %s\n", event.Type, event.Repo.Name)
		}
	},
}

func main() {
	rootCmd.AddCommand(activityCmd)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
