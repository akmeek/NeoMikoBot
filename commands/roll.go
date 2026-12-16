package commands

import (
	"fmt"
	"log"
	"math/rand/v2"

	"github.com/bwmarrin/discordgo"
)

const limit = int64(1000)

var rollCommand = &discordgo.ApplicationCommand{
	Name:        "roll",
	Description: "Roll a random number",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionInteger,
			Name:        "limit",
			Description: "Limit of the roll (default: 100)",
			Required:    false,
			MinValue:    float64Ptr(2),
			MaxValue:    float64(limit),
		},
	},
}

func handleRoll(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	max := int64(100)

	for _, opt := range ic.ApplicationCommandData().Options {
		if opt.Name == "limit" {
			max = opt.IntValue()
		}
	}
	log.Printf("roll invoked with sides=%d", max)

	if max > limit {
		err := s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("Limit is %d.", limit),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		if err != nil {
			log.Println("error responding with limit: ", err)
		}
		return
	}

	if max < 2 {
		max = 2
	}

	username := "User"
	if ic.Member != nil && ic.Member.User != nil {
		username = ic.Member.User.GlobalName
	} else if ic.User != nil {
		username = ic.User.Username
	}

	result := rand.IntN(int(max)) + 1
	msg := fmt.Sprintf("Rolling %d...\n%s rolls %d point(s)", max, username, result)

	err := s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
		},
	})
	if err != nil {
		log.Println("error responding to /roll:", err)
	}
}
