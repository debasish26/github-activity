package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Repo struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Event struct {
	Id        string    `json:"id"`
	EventType string `json:"type"`
	Repo      Repo   `json:"repo"`
}

func getEvents(args string) []Event {
	myUrl := "https://api.github.com/users/" + args + "/events"
	res, err := http.Get(myUrl)
	if err != nil {
		fmt.Println("Error Getting Response", err)
	}

	var events []Event
	err = json.NewDecoder(res.Body).Decode(&events)

	return events
}

func printEvents(events []Event) {
	for _, event := range events {
		switch event.EventType {
		case "PushEvent":
			fmt.Println("- Pushed commits to", event.Repo.Name)

		case "CreateEvent":
			fmt.Println("- Created repository", event.Repo.Name)

		case "WatchEvent":
			fmt.Println("- Starred", event.Repo.Name)

		case "ForkEvent":
			fmt.Println("- Forked", event.Repo.Name)

		case "IssuesEvent":
			fmt.Println("- Opened an issue in", event.Repo.Name)

		default:
			fmt.Println("-", event.EventType, "in", event.Repo.Name)
		}
	}
}

func main() {
	args := os.Args

	events := getEvents(args[1])

	printEvents(events)

}
