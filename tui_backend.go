package main

import (
	"sort"

	"github.com/dim-an/cod/server"
	"github.com/dim-an/cod/tui"
)

// tuiBackend connects `cod tui` to the daemon and the config file.
type tuiBackend struct {
	client *server.Client
}

func (b tuiBackend) ListCommands() (items []tui.Item, err error) {
	req := server.ListCommandsRequest{Selectors: []string{"/**"}}
	rsp := server.ListCommandsResponse{}
	err = b.client.Request(&req, &rsp)
	if err != nil {
		return
	}
	sort.Sort(byApplication(rsp.CommandItems))
	for _, c := range rsp.CommandItems {
		item := tui.Item{
			ID:          c.Id,
			Name:        "<broken>",
			Description: normalizeDescription(c.Description),
			Mode:        string(c.Mode),
		}
		if c.Command != nil {
			item.Name = shortCommandName(c.Command.Args)
		}
		for _, comp := range c.Completions {
			line := comp.Flag
			if comp.Description != "" {
				line += "  " + normalizeDescription(comp.Description)
				item.Described++
			}
			item.Completions = append(item.Completions, line)
		}
		items = append(items, item)
	}
	return
}

func (b tuiBackend) RemoveCommand(id int64) error {
	req := server.RemoveCommandsRequest{HelpPageIds: []int64{id}}
	return b.client.Request(&req, &server.RemoveCommandsResponse{})
}

func (b tuiBackend) UpdateCommand(id int64) error {
	req := server.ListCommandsRequest{Selectors: []string{"/**"}}
	rsp := server.ListCommandsResponse{}
	if err := b.client.Request(&req, &rsp); err != nil {
		return err
	}
	for _, c := range rsp.CommandItems {
		if c.Id == id && c.Command != nil {
			upd := server.UpdateHelpPageRequest{Id: id, Command: *c.Command}
			return b.client.Request(&upd, &server.UpdateHelpPageResponse{})
		}
	}
	return nil
}

func (b tuiBackend) ListIgnoreRules() ([]string, error) {
	return server.ListIgnoreRules(userConfigPath())
}

func (b tuiBackend) RemoveIgnoreRule(executable string) error {
	return server.RemoveIgnoreRule(userConfigPath(), executable)
}

func tuiMain() {
	app := NewApplication()
	defer app.Close()
	verifyFatal(tui.Run(tuiBackend{client: app.Client()}))
}
