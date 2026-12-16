package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

type HandlerFunc func(s *discordgo.Session, ic *discordgo.InteractionCreate)

// Command associe la définition Discord à sa fonction d'exécution.
type Command struct {
	Definition *discordgo.ApplicationCommand
	Handler    HandlerFunc
}

var registry = []Command{
	{
		Definition: testCommand,
		Handler:    handleTest,
	},
}

var byName = buildIndex(registry)

func buildIndex(cmds []Command) map[string]HandlerFunc {
	m := make(map[string]HandlerFunc, len(cmds))
	for _, c := range cmds {
		m[c.Definition.Name] = c.Handler
	}
	return m
}

// Definitions retourne toutes les commandes à synchroniser avec Discord.
func Definitions() []*discordgo.ApplicationCommand {
	defs := make([]*discordgo.ApplicationCommand, 0, len(registry))
	for _, c := range registry {
		defs = append(defs, c.Definition)
	}
	return defs
}

// Handle exécute le handler correspondant à l'interaction reçue.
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
