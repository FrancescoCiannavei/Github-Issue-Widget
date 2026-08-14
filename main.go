package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/joho/godotenv"
)

const appID = "com.ciannavei.issuewidget"

type Issue struct {
	Number     int       `json:"number"`
	Title      string    `json:"title"`
	State      string    `json:"state"`
	HTMLURL    string    `json:"html_url"`
	UpdatedAt  time.Time `json:"updated_at"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	a := app.NewWithID(appID)
	w := a.NewWindow("Issue Widget")

	var issues []Issue

	status := widget.NewLabel("Loading…")

	list := widget.NewList(
		func() int {
			return len(issues)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			issue := issues[i]
			o.(*widget.Label).SetText(fmt.Sprintf("%s#%d  %s", issue.Repository.FullName, issue.Number, issue.Title))
		},
	)

	list.OnSelected = func(i widget.ListItemID) {
		if u, err := url.Parse(issues[i].HTMLURL); err == nil {
			_ = a.OpenURL(u)
		}
		list.UnselectAll()
	}

	w.SetContent(container.NewBorder(status, nil, nil, nil, list))

	go func() {
		result, err := getIssues(token(a))

		// The Fyne driver is not goroutine-safe; UI writes must be marshalled
		// back onto the main thread.
		fyne.Do(func() {
			if err != nil {
				status.SetText(err.Error())
				return
			}

			issues = result
			status.SetText(fmt.Sprintf("%d open issues", len(result)))
			list.Refresh()
		})
	}()

	w.Resize(fyne.NewSize(480, 640))
	w.ShowAndRun()
}

// token prefers stored preferences, which is the only path available on
// Android, and falls back to the environment for desktop development.
func token(a fyne.App) string {
	if t := a.Preferences().String("github_token"); t != "" {
		return t
	}

	return os.Getenv("GITHUB_TOKEN")
}

func getIssues(token string) ([]Issue, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/issues?filter=assigned&state=open&per_page=100", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github: unexpected status %s", resp.Status)
	}

	var issues []Issue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("decode issues: %w", err)
	}

	return issues, nil
}
