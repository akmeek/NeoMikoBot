package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var xivcreateeventCommand = &discordgo.ApplicationCommand{
	Name:        "xivcreateevent",
	Description: "Create a FFXIV event",
}

func handleXivcreateevent(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	err := s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "tesuto",
		},
	})
	if err != nil {
		log.Println("error responding to xivcreateevent", err)
	}
}
