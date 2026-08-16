package main

import (
	"Github-Issue-Widget/utils"

	"fmt"
	"log"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/joho/godotenv"
)

const appID = "com.ciannavei.issuewidget"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using environment variables")
	}

	a := app.NewWithID(appID)
	w := a.NewWindow("Issue Widget")

	var issues []utils.Issue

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
		result, err := utils.GetIssues(utils.Token(a))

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
