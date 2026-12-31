package main

import (
	"log"

	"hbasegui/internal/db"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

func main() {
	database, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}

	nav := fluidui.NewNav("overview")
	search := fluidui.NewProperty("")

	page := func(title, body string, more ...fluidui.Element) fluidui.Element {
		return fluidui.FlexColumn(append([]fluidui.Element{
			fluidui.NewTypography(title, fluidui.TypographyProps{Style: fluidui.Heading3}),
			fluidui.Text(body).Muted(),
		}, more...)...).Gap(8)
	}
	tile := func(label, value string) fluidui.Element {
		return fluidui.Card(
			fluidui.Text(label).Muted().FontSize(13),
			fluidui.Text(value).FontSize(24).Weight(600),
		).Grow(1).Basis(fluidui.Px(0))
	}

	content := func() fluidui.Element {
		navbar := fluidui.FlexRow(
			fluidui.Text("hbasegui").Weight(600).FontSize(16),
			fluidui.FlexRow().Grow(1),
			fluidui.Input().Placeholder("Search").BindValue(search).Width(fluidui.Px(240)),
			fluidui.Button("Help").Variant(fluidui.Ghost),
			fluidui.NewAvatar(fluidui.AvatarProps{Fallback: "ME"}),
		).Align(fluidui.AlignCenter).Gap(12).Padding(10, 16).WindowDrag()

		sidebar := fluidui.NewSidebar(fluidui.SidebarOptions{
			Items: []fluidui.SidebarItem{
				{Value: "overview", Text: "Overview"},
				{Value: "reports", Text: "Reports"},
				{Value: "team", Text: "Team"},
				{Value: "settings", Text: "Settings"},
			},
			Active: "overview",
		}).BindValue(nav)

		pages := fluidui.Pages(nav).
			Page("overview", page("Overview", "What matters most, at a glance.",
				fluidui.FlexRow(tile("Visitors", "1,204"), tile("Orders", "86"), tile("Revenue", "$4,310")).Gap(12).Margin(12, 0, 0, 0),
			)).
			Page("reports", page("Reports", "Put your reports here.")).
			Page("team", page("Team", "Put the people you work with here.")).
			Page("settings", page("Settings", "Put your settings here."))

		return fluidui.FlexColumn(
			navbar,
			fluidui.NewSeparator(),
			fluidui.FlexRow(sidebar, fluidui.FlexColumn(pages).Grow(1).Padding(24)).Grow(1),
		).Fill()
	}

	app := application.New(application.Options{
		Name: "hbasegui",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: func() {
			_ = database.Close()
		},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "hbasegui", Width: 1000, Height: 640, MinWidth: 640, MinHeight: 400,
		Content: window.Content(content),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
