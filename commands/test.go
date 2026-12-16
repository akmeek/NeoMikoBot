package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var testCommand = &discordgo.ApplicationCommand{
	Name:        "test",
	Description: "Replies with yes",
}

func handleTest(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	err := s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "yes",
		},
	})
	if err != nil {
		log.Println("error responding to /test:", err)
	}
}
