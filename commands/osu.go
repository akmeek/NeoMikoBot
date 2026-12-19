package commands

import (
	"fmt"
	"go-discord-bot/osu"
	"log"
	"sort"
	"strings"

	"github.com/bwmarrin/discordgo"
	"golang.org/x/text/cases"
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

func statusColor(status string) int {
	switch strings.ToLower(status) {
	case "ranked", "approved":
		return 0xFF66AA
	case "loved":
		return 0xA855F7
	case "qualified":
		return 0x38BDF8
	case "pending", "wip":
		return 0xFACC15
	case "graveyard":
		return 0x6B7280
	default:
		return 0x2B2D31
	}
}

func diffEmoji(sr float64) string {
	switch {
	case sr < 1.0:
		return "<:stars_00:1583974833606107318>"
	case sr < 2.0:
		return "<:stars_10:1583974868599177327>"
	case sr < 3.0:
		return "<:stars_20:1583974972873904299>"
	case sr < 4.0:
		return "<:stars_30:1583975117782909078>"
	case sr < 5.0:
		return "<:stars_40:1583975187085266954>"
	case sr < 6.0:
		return "<:stars_50:1583975234762051654>"
	case sr < 7.0:
		return "<:stars_60:1583975273349775381>"
	case sr < 8.0:
		return "<:stars_70:1583975321798180894>"
	case sr < 9.0:
		return "<:stars_80:1583975363766124554>"
	default:
		return "<:stars_90:1583975405029826560>"
	}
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

	beatmapset, err := r.osuClient.GetMap(mapid)
	if err != nil {
		log.Println("osu GetMap error:", err)
		msg := fmt.Sprintf("Beatmapset `%s` not found.", mapid)
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &msg})
		return
	}

	duration := "N/A"
	if len(beatmapset.Beatmaps) > 0 {
		total := beatmapset.Beatmaps[0].TotalLength
		duration = fmt.Sprintf("%d:%02d", total/60, total%60)
	}

	// BPM (%g affiche "200" au lieu de "200.00", et garde les décimales si besoin ex. "172.5")
	bpm := fmt.Sprintf("%g", beatmapset.BPM)

	caser := cases.Title(language.English)
	statusupper := caser.String(beatmapset.Status)

	downloadURL := fmt.Sprintf("https://osu.ppy.sh/d/%d", beatmapset.ID)
	btctURL := fmt.Sprintf("https://beatconnect.io/b/%d", beatmapset.ID)

	downloadLinks := fmt.Sprintf("[osu](%s)", downloadURL)
	if beatmapset.Video {
		downloadLinks += fmt.Sprintf(" | [novid](%s?noVideo=1)", downloadURL)
	}
	downloadLinks += fmt.Sprintf(" | [btct](%s)", btctURL)

	msg := fmt.Sprintf(
		"**Length:** %v **BPM:** %s\n"+
			"**Download:** %s",
		duration, bpm,
		downloadLinks,
	)

	footermsg := fmt.Sprintf(
		"%s",
		statusupper,
	)
	if (beatmapset.Status == "ranked" || beatmapset.Status == "approved" || beatmapset.Status == "loved") && beatmapset.RankedDate != nil {
		footermsg += fmt.Sprintf(" | %s", beatmapset.RankedDate.UTC().Format("02 Jan 2006"))
	} else {
		footermsg += fmt.Sprintf(" | last updated %s", beatmapset.LastUpdated.UTC().Format("02 Jan 2006"))
	}

	//difficulties listing
	diffs := make([]osu.Beatmap, len(beatmapset.Beatmaps))

	copy(diffs, beatmapset.Beatmaps)

	sort.Slice(diffs, func(i, j int) bool {
		if diffs[i].DifficultyRating == diffs[j].DifficultyRating {
			return diffs[i].Version < diffs[j].Version
		}
		return diffs[i].DifficultyRating < diffs[j].DifficultyRating
	})

	var b strings.Builder
	for _, d := range diffs {
		fmt.Fprintf(&b, "%s **%.2f★** — [%s](https://osu.ppy.sh/b/%d)\n", diffEmoji(d.DifficultyRating), d.DifficultyRating, d.Version, d.ID)
	}

	fields := []*discordgo.MessageEmbedField{
		{
			Name: fmt.Sprintf("Difficulties (%d)", len(diffs)),

			Value:  b.String(),
			Inline: false,
		},
	}

	embed := &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name: fmt.Sprintf("%s - %s by %s", beatmapset.Artist, beatmapset.Title, beatmapset.Creator),
			URL:  fmt.Sprintf("https://osu.ppy.sh/beatmapsets/%d", beatmapset.ID),
		},
		Description: msg,
		Color:       statusColor(beatmapset.Status),
		Fields:      fields,
		Image: &discordgo.MessageEmbedImage{
			URL: beatmapset.Covers.Cover,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: footermsg,
		},
	}

	_, err = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})

}
