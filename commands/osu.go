package commands

import (
	"fmt"
	"log"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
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

var osumapCommand = &discordgo.ApplicationCommand{
	Name:        "osumap",
	Description: "Display osu! map details",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "mapid",
			Description: "Beatmapset ID",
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

	p := message.NewPrinter(language.English)
	rank := "Unranked"
	// si le rank existe bel et bien, on l'affecte a notre variable rank
	if user.Statistics.GlobalRank != nil {
		rank = "#" + p.Sprintf("%d", *user.Statistics.GlobalRank)
	}

	countryRank := "#Unranked"
	if user.Statistics.CountryRank != nil {
		countryRank = "#" + p.Sprintf("%d", *user.Statistics.CountryRank)
	}

	peakRank := "N/A"
	peakDate := "Unknown"
	joinDate := "Unknown"

	if user.RankHighest != nil {
		if user.RankHighest.Rank > 0 {
			peakRank = "#" + p.Sprintf("%d", user.RankHighest.Rank)
		}
		if user.RankHighest.UpdatedAt != nil {
			peakDate = user.RankHighest.UpdatedAt.UTC().Format("02 Jan 2006")
		}
	}

	if user.JoinDate != nil {
		joinDate = user.JoinDate.UTC().Format("02 Jan 2006")
	}

	//composition du message avec les stats qu'on affiche
	msg := fmt.Sprintf(
		"◉ **Bancho Rank:** %s (%s%s)\n"+
			"● **Date joined:** %v\n"+
			"● **Peak rank: ** %s **From:** %v\n"+
			"● **Level:** %v **Progress to next level:** %.0f%%\n"+
			"● **PP:** %v **Acc:** %.2f%%\n"+
			"● **Playcount:** %v (%v hrs)\n"+
			"● **Ranks:** SSH `%v` SS `%v` SH `%v` S `%v` A `%v`",
		rank, user.Country.Code, countryRank,
		joinDate,
		peakRank, peakDate,
		user.Statistics.Level.Current, user.Statistics.Level.Progress,
		user.Statistics.PP, user.Statistics.HitAcc,
		user.Statistics.PlayCount, user.Statistics.PlayTime/3600,
		user.Statistics.GradeCounts.SSH, user.Statistics.GradeCounts.SS, user.Statistics.GradeCounts.SH, user.Statistics.GradeCounts.S, user.Statistics.GradeCounts.A,
	)

	embed := &discordgo.MessageEmbed{
		Color:       0xFF66AA,
		Description: msg,
		Author: &discordgo.MessageEmbedAuthor{
			Name: "osu! Standard Profile for " + user.Username,
			URL:  fmt.Sprintf("https://osu.ppy.sh/users/%d", user.ID),
		},
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: user.AvatarUrl,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "from https://osu.ppy.sh",
		},
	}

	//affichage de la réponse finale
	_, err = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}

func (r *Registry) handleOsumap(s *discordgo.Session, ic *discordgo.InteractionCreate) {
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

	mapid := ic.ApplicationCommandData().Options[0].StringValue()

	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	beatmap, err := r.osuClient.GetMap(mapid)
	if err != nil {
		log.Println("osu GetMap error:", err)
		msg := fmt.Sprintf("Beatmapset `%s` not found.", mapid)
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &msg})
		return
	}

	msg := fmt.Sprintf(
		"◉ **Map name:** %s\n"+
			"● **Mapped by** %v\n"+
			"● **Artist:** %v\n"+
			"● **Status:** %v",
		beatmap.Title,
		beatmap.Creator,
		beatmap.Artist,
		beatmap.Status,
	)

	embed := &discordgo.MessageEmbed{
		Color:       0xFF66AA,
		Description: msg,
		Author: &discordgo.MessageEmbedAuthor{
			Name: beatmap.Title,
			URL:  fmt.Sprintf("https://osu.ppy.sh/beatmapsets/%d", beatmap.ID),
		},
		Image: &discordgo.MessageEmbedImage{
			URL: beatmap.Covers.Cover,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "from https://osu.ppy.sh",
		},
	}

	_, err = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})

}
