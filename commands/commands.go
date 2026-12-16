package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

type HandlerFunc func(s *discordgo.Session, ic *discordgo.InteractionCreate)

type Command struct {
	Definition *discordgo.ApplicationCommand
	Handler    HandlerFunc
}

var registry = []Command{
	{
		Definition: testCommand,
		Handler:    handleTest,
	},
	{
		Definition: rollCommand,
		Handler:    handleRoll,
	},
}

func float64Ptr(v float64) *float64 {
	return &v
}

func resolveUsername(ic *discordgo.InteractionCreate) string {
	if ic.Member != nil && ic.Member.User != nil {
		if ic.Member.User.GlobalName != "" {
			return ic.Member.User.GlobalName
		}
		if ic.Member.User.Username != "" {
			return ic.Member.User.Username
		}
	}

	if ic.User != nil {
		if ic.User.GlobalName != "" {
			return ic.User.GlobalName
		}
		if ic.User.Username != "" {
			return ic.User.Username
		}
	}

	return "User"
}

var byName = buildIndex(registry)

func buildIndex(cmds []Command) map[string]HandlerFunc {
	m := make(map[string]HandlerFunc, len(cmds))
	for _, c := range cmds {
		m[c.Definition.Name] = c.Handler
	}
	return m
}

func Definitions() []*discordgo.ApplicationCommand {
	defs := make([]*discordgo.ApplicationCommand, 0, len(registry))
	for _, c := range registry {
		defs = append(defs, c.Definition)
	}
	return defs
}

func Handle(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if ic.Type != discordgo.InteractionApplicationCommand {
		return
	}

	name := ic.ApplicationCommandData().Name
	handler, ok := byName[name]
	if !ok {
		log.Printf("unknown command received: %s", name)
		return
	}

	handler(s, ic)
}
