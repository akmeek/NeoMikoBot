package commands

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
)

var osuprofileCommand = &discordgo.ApplicationCommand{
	Name:        "osuprofile",
	Description: "Display osu! player stats",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "username",
			Description: "osu! username",
			Required:    true,
		},
	},
}

func (r *Registry) handleOsuprofile(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if r.osuClient == nil {
		_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "osu! client is not configured.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	//récupère la valeur saisie par l'utilisateur
	username := ic.ApplicationCommandData().Options[0].StringValue()

	// Indique à Discord qu'on réfléchit pendant l'appel réseau
	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	user, err := r.osuClient.GetUser(username)
	if err != nil {
		log.Println("osu GetUser error:", err)
		msg := fmt.Sprintf("Player `%s` not found.", username)
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &msg})
		return
	}

	rank := "Unranked"
	// si le rank existe bel et bien, on l'affecte a notre variable rank
	if user.Statistics.GlobalRank != nil {
		rank = fmt.Sprintf("#%d", *user.Statistics.GlobalRank)
	}

	//composition du message avec les stats qu'on affiche
	msg := fmt.Sprintf(
		"**%s** (%s) — Rank: **%s** | PP: **%.2f** | Acc: **%.2f%%**",
		user.Username,
		user.Country.Code,
		rank,
		user.Statistics.PP,
		user.Statistics.HitAcc,
	)

	//affichage de la réponse finale
	_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &msg})
}
