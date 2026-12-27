package commands

import (
	"errors"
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
			Required:    false,
		},
	},
}

var osumapCommand = &discordgo.ApplicationCommand{
	Name:        "osumap",
	Description: "Display osu! map details",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "link",
			Description: "Link of the map",
			Required:    true,
		},
	},
}

var osulinkCommand = &discordgo.ApplicationCommand{
	Name:        "osulink",
	Description: "Link or unlink your osu! account.",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "set",
			Description: "Link your osu! username.",
			Type:        discordgo.ApplicationCommandOptionSubCommand,
			Options: []*discordgo.ApplicationCommandOption{
				{
					Name:        "username",
					Description: "Your osu! username.",
					Type:        discordgo.ApplicationCommandOptionString,
					Required:    true,
				},
			},
		},
		{
			Name:        "remove",
			Description: "Remove your linked osu! account.",
			Type:        discordgo.ApplicationCommandOptionSubCommand,
		},
	},
}

var whoamiCommand = &discordgo.ApplicationCommand{
	Name:        "whoami",
	Description: "Check which osu! account is linked to your Discord profile.",
}

var osurecentCommand = &discordgo.ApplicationCommand{
	Name:        "osurecent",
	Description: "Display the most recent osu! score (defaults to your linked account).",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "username",
			Description: "osu! username (optional if linked)",
			Required:    false,
		},
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "mode",
			Description: "Game mode (osu, taiko, fruits, mania)",
			Required:    false,
		},
	},
}

var osutopCommand = &discordgo.ApplicationCommand{
	Name:        "osutop",
	Description: "Display top 5 osu! plays (defaults to your linked account).",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "username",
			Description: "osu! username (optional if linked)",
			Required:    false,
		},
		{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        "mode",
			Description: "Game mode (osu, taiko, fruits, mania)",
			Required:    false,
		},
	},
}

func (r *Registry) resolveOsuUsername(ic *discordgo.InteractionCreate, explicit string) (string, error) {
	if trimmed := strings.TrimSpace(explicit); trimmed != "" {
		return trimmed, nil
	}

	discordID := interactionUserID(ic)
	if r.osuLinks == nil || discordID == "" {
		return "", osu.ErrNotLinked
	}

	link, ok := r.osuLinks.Get(discordID)
	if !ok || strings.TrimSpace(link.OsuUsername) == "" {
		return "", osu.ErrNotLinked
	}
	return link.OsuUsername, nil
}

func interactionUserID(ic *discordgo.InteractionCreate) string {
	if ic.Member != nil && ic.Member.User != nil {
		return ic.Member.User.ID
	}
	if ic.User != nil {
		return ic.User.ID
	}
	return ""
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

func findBeatmap(beatmaps []osu.Beatmap, targetID int64) (osu.Beatmap, bool) {
	for _, b := range beatmaps {
		if b.ID == targetID {
			return b, true
		}
	}
	return osu.Beatmap{}, false
}

func buildBeatmapsetEmbed(beatmapset *osu.Beatmapset) *discordgo.MessageEmbed {
	duration := "N/A"
	if len(beatmapset.Beatmaps) > 0 {
		total := beatmapset.Beatmaps[0].TotalLength
		duration = fmt.Sprintf("%d:%02d", total/60, total%60)
	}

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
		duration, bpm, downloadLinks,
	)

	footermsg := statusupper
	if (beatmapset.Status == "ranked" || beatmapset.Status == "approved" || beatmapset.Status == "loved") && beatmapset.RankedDate != nil {
		footermsg += fmt.Sprintf(" | %s", beatmapset.RankedDate.UTC().Format("02 Jan 2006"))
	} else {
		footermsg += fmt.Sprintf(" | last updated %s", beatmapset.LastUpdated.UTC().Format("02 Jan 2006"))
	}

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

	return &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name: fmt.Sprintf("%s - %s by %s", beatmapset.Artist, beatmapset.Title, beatmapset.Creator),
			URL:  fmt.Sprintf("https://osu.ppy.sh/beatmapsets/%d", beatmapset.ID),
		},
		Description: msg,
		Color:       statusColor(beatmapset.Status),
		Fields: []*discordgo.MessageEmbedField{
			{
				Name:   fmt.Sprintf("Difficulties (%d)", len(diffs)),
				Value:  b.String(),
				Inline: false,
			},
		},
		Image: &discordgo.MessageEmbedImage{
			URL: beatmapset.Covers.Cover,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: footermsg,
		},
	}
}

func buildBeatmapEmbed(beatmapset *osu.Beatmapset, d osu.Beatmap) *discordgo.MessageEmbed {
	bpm := d.BPM
	if bpm == 0 {
		bpm = beatmapset.BPM
	}

	od := d.OD
	if od == 0 {
		od = d.Accuracy
	}

	total := d.TotalLength
	if total == 0 && len(beatmapset.Beatmaps) > 0 {
		total = beatmapset.Beatmaps[0].TotalLength
	}
	duration := fmt.Sprintf("%d:%02d", total/60, total%60)

	downloadURL := fmt.Sprintf("https://osu.ppy.sh/d/%d", beatmapset.ID)
	btctURL := fmt.Sprintf("https://beatconnect.io/b/%d", beatmapset.ID)
	downloadLinks := fmt.Sprintf("[osu](%s)", downloadURL)
	if beatmapset.Video {
		downloadLinks += fmt.Sprintf(" | [novid](%s?noVideo=1)", downloadURL)
	}
	downloadLinks += fmt.Sprintf(" | [btct](%s)", btctURL)

	caser := cases.Title(language.English)
	footermsg := caser.String(beatmapset.Status)
	if (beatmapset.Status == "ranked" || beatmapset.Status == "approved" || beatmapset.Status == "loved") && beatmapset.RankedDate != nil {
		footermsg += fmt.Sprintf(" | %s", beatmapset.RankedDate.UTC().Format("02 Jan 2006"))
	} else {
		footermsg += fmt.Sprintf(" | last updated %s", beatmapset.LastUpdated.UTC().Format("02 Jan 2006"))
	}

	desc := strings.Join([]string{
		fmt.Sprintf("**Length:** %s **BPM:** %g", duration, bpm),
		fmt.Sprintf("**Download:** %s\n", downloadLinks),
		fmt.Sprintf("%s __%s__", diffEmoji(d.DifficultyRating), d.Version),
		fmt.Sprintf("● Difficulty: **%.2f★** | **Max Combo:** %dx", d.DifficultyRating, d.MaxCombo),
		fmt.Sprintf("● **CS:** %.1f | **AR:** %.1f | **OD:** %.1f | **HP:** %.1f", d.CS, d.AR, od, d.Drain),
	}, "\n")

	mode := d.Mode
	if mode == "" {
		mode = "osu"
	}

	return &discordgo.MessageEmbed{
		Author: &discordgo.MessageEmbedAuthor{
			Name: fmt.Sprintf("%s - %s by %s", beatmapset.Artist, beatmapset.Title, beatmapset.Creator),
			URL:  fmt.Sprintf("https://osu.ppy.sh/beatmapsets/%d#%s/%d", beatmapset.ID, mode, d.ID),
		},
		Description: desc,
		Color:       statusColor(beatmapset.Status),
		Image: &discordgo.MessageEmbedImage{
			URL: beatmapset.Covers.Cover,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: footermsg,
		},
	}
}

func (r *Registry) handleOsuprofile(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if r.osuClient == nil {
		respondEphemeral(s, ic, "osu! client is not configured.")
		return
	}

	var explicitUsername, mode string
	for _, opt := range ic.ApplicationCommandData().Options {
		switch opt.Name {
		case "username":
			explicitUsername = strings.TrimSpace(opt.StringValue())
		case "mode":
			mode = strings.TrimSpace(opt.StringValue())
		}
	}

	username, err := r.resolveOsuUsername(ic, explicitUsername)
	if err != nil {
		if errors.Is(err, osu.ErrNotLinked) {
			respondEphemeral(s, ic, "No username provided and no osu! account linked. Use `/osulink set <username>`.")
			return
		}
		respondEphemeral(s, ic, "Unable to resolve osu! username.")
		return
	}

	r.renderOsuProfile(s, ic, username, mode)
}

func buildOsuProfileEmbed(user *osu.User, mode string) *discordgo.MessageEmbed {
	p := message.NewPrinter(language.English)

	rank := "Unranked"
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

	modeLabel := "Standard"
	if mode != "" {
		modeLabel = mode
	}

	return &discordgo.MessageEmbed{
		Color:       0xFF66AA,
		Description: msg,
		Author: &discordgo.MessageEmbedAuthor{
			Name: fmt.Sprintf("osu! %s Profile for %s", modeLabel, user.Username),
			URL:  fmt.Sprintf("https://osu.ppy.sh/users/%d", user.ID),
		},
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: user.AvatarUrl,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "from https://osu.ppy.sh",
		},
	}
}

func formatMods(mods []string) string {
	if len(mods) == 0 {
		return "NM"
	}
	return strings.Join(mods, "")
}

func buildRecentScoreEmbed(user *osu.User, sc osu.Score) *discordgo.MessageEmbed {
	pp := "N/A"
	if sc.PP != nil {
		pp = fmt.Sprintf("%.2fpp", *sc.PP)
	}
	acc := sc.Accuracy * 100

	desc := fmt.Sprintf(
		"▸ **%s** (+%s) ▸ **%s** ▸ %.2f%%\n"+
			"▸ %dx/%dx ▸ [%d/%d/%d/%d]",
		sc.Rank, formatMods(sc.Mods), pp, acc,
		sc.MaxCombo, sc.Beatmap.MaxCombo,
		sc.Statistics.Count300, sc.Statistics.Count100, sc.Statistics.Count50, sc.Statistics.CountMiss,
	)

	return &discordgo.MessageEmbed{
		Color: 0xFF66AA,
		Author: &discordgo.MessageEmbedAuthor{
			Name:    fmt.Sprintf("%s - %s [%s] (%.2f★)", sc.Beatmapset.Artist, sc.Beatmapset.Title, sc.Beatmap.Version, sc.Beatmap.DifficultyRating),
			URL:     fmt.Sprintf("https://osu.ppy.sh/b/%d", sc.Beatmap.ID),
			IconURL: user.AvatarUrl,
		},
		Description: desc,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: sc.Beatmapset.Covers.List,
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "Recent score for " + user.Username,
		},
	}
}

func buildTopScoresEmbed(user *osu.User, scores []osu.Score) *discordgo.MessageEmbed {
	var b strings.Builder
	for i, sc := range scores {
		pp := "N/A"
		if sc.PP != nil {
			pp = fmt.Sprintf("%.2fpp", *sc.PP)
		}
		fmt.Fprintf(
			&b,
			"**#%d** [%s - %s [%s]](https://osu.ppy.sh/b/%d) +%s\n"+
				"▸ **%s** ▸ **%s** ▸ %.2f%% ▸ %dx [%d/%d/%d/%d]\n\n",
			i+1,
			sc.Beatmapset.Artist, sc.Beatmapset.Title, sc.Beatmap.Version, sc.Beatmap.ID,
			formatMods(sc.Mods),
			sc.Rank, pp, sc.Accuracy*100, sc.MaxCombo,
			sc.Statistics.Count300, sc.Statistics.Count100, sc.Statistics.Count50, sc.Statistics.CountMiss,
		)
	}

	return &discordgo.MessageEmbed{
		Color: 0xFF66AA,
		Author: &discordgo.MessageEmbedAuthor{
			Name:    fmt.Sprintf("Top %d osu! plays for %s", len(scores), user.Username),
			URL:     fmt.Sprintf("https://osu.ppy.sh/users/%d", user.ID),
			IconURL: user.AvatarUrl,
		},
		Description: b.String(),
		Footer: &discordgo.MessageEmbedFooter{
			Text: "from https://osu.ppy.sh",
		},
	}
}

func (r *Registry) renderOsuProfile(s *discordgo.Session, ic *discordgo.InteractionCreate, username, mode string) {
	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	editError := func(text string) {
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
			Content: &text,
		})
	}

	// Adapte selon la signature exacte de ton client osu!
	profile, err := r.osuClient.GetUser(username)
	if err != nil || profile == nil {
		log.Println("osu GetUser error:", err)
		editError(fmt.Sprintf("Could not load osu! profile for **%s**.", username))
		return
	}

	embed := buildOsuProfileEmbed(profile, mode) // ta logique d'embed actuelle
	_, err = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	if err != nil {
		log.Println("InteractionResponseEdit error:", err)
	}
}

func (r *Registry) handleWhoami(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	discordID := interactionUserID(ic)
	if discordID == "" {
		respondEphemeral(s, ic, "Unable to identify your Discord account.")
		return
	}

	if r.osuLinks == nil {
		respondEphemeral(s, ic, "Link storage is not configured.")
		return
	}

	link, ok := r.osuLinks.Get(discordID)
	if !ok || strings.TrimSpace(link.OsuUsername) == "" {
		respondEphemeral(s, ic, "You haven't linked an osu! account yet. Use `/osulink set <username>`.")
		return
	}

	msg := fmt.Sprintf("You are **%s**.", link.OsuUsername)
	if link.OsuUserID > 0 {
		msg = fmt.Sprintf("You are [**%s**](https://osu.ppy.sh/users/%d).", link.OsuUsername, link.OsuUserID)
	}

	respondEphemeral(s, ic, msg)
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

	// Defer tout de suite pour éviter le timeout des 3s pendant les appels API
	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	editError := func(text string) {
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
			Content: &text,
		})
	}

	query := ic.ApplicationCommandData().Options[0].StringValue()

	parsed, err := osu.ParseMapInput(query)
	if err != nil {
		editError("Invalid osu! beatmap ID or URL.")
		return
	}

	if parsed.BeatmapsetID == 0 && parsed.BeatmapID != 0 {
		bm, err := r.osuClient.GetMap(fmt.Sprint(parsed.BeatmapID))
		if err != nil {
			log.Println("osu GetMap error:", err)
			editError(fmt.Sprintf("Beatmap `%d` not found.", parsed.BeatmapID))
			return
		}
		parsed.BeatmapsetID = bm.ID
	}

	beatmapset, err := r.osuClient.GetMap(fmt.Sprint(parsed.BeatmapsetID))
	if err != nil {
		log.Println("osu GetBeatmap error:", err)
		editError(fmt.Sprintf("Beatmapset `%d` not found.", parsed.BeatmapsetID))
		return
	}

	var embed *discordgo.MessageEmbed
	if parsed.BeatmapID != 0 {
		if diff, ok := findBeatmap(beatmapset.Beatmaps, parsed.BeatmapID); ok {
			embed = buildBeatmapEmbed(beatmapset, diff)
		}
	}
	if embed == nil {
		embed = buildBeatmapsetEmbed(beatmapset)
	}

	_, err = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
	if err != nil {
		log.Println("InteractionResponseEdit error:", err)
	}
}

func (r *Registry) handleOsurecent(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if r.osuClient == nil {
		respondEphemeral(s, ic, "osu! client is not configured.")
		return
	}

	var explicitUsername, mode string
	for _, opt := range ic.ApplicationCommandData().Options {
		switch opt.Name {
		case "username":
			explicitUsername = strings.TrimSpace(opt.StringValue())
		case "mode":
			mode = strings.TrimSpace(opt.StringValue())
		}
	}

	username, err := r.resolveOsuUsername(ic, explicitUsername)
	if err != nil {
		if errors.Is(err, osu.ErrNotLinked) {
			respondEphemeral(s, ic, "No username provided and no osu! account linked. Use `/osulink set <username>`.")
			return
		}
		respondEphemeral(s, ic, "Unable to resolve osu! username.")
		return
	}

	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	editError := func(text string) {
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &text})
	}

	user, err := r.osuClient.GetUser(username)
	if err != nil || user == nil {
		editError(fmt.Sprintf("Could not load osu! profile for **%s**.", username))
		return
	}

	scores, err := r.osuClient.GetUserScores(user.ID, "recent", mode, 1, true)
	if err != nil {
		log.Println("osu GetUserScores (recent) error:", err)
		editError("Failed to fetch recent score.")
		return
	}
	if len(scores) == 0 {
		editError(fmt.Sprintf("No recent plays found for **%s**.", user.Username))
		return
	}

	embed := buildRecentScoreEmbed(user, scores[0])
	_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}

func (r *Registry) handleOsutop(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if r.osuClient == nil {
		respondEphemeral(s, ic, "osu! client is not configured.")
		return
	}

	var explicitUsername, mode string
	for _, opt := range ic.ApplicationCommandData().Options {
		switch opt.Name {
		case "username":
			explicitUsername = strings.TrimSpace(opt.StringValue())
		case "mode":
			mode = strings.TrimSpace(opt.StringValue())
		}
	}

	username, err := r.resolveOsuUsername(ic, explicitUsername)
	if err != nil {
		if errors.Is(err, osu.ErrNotLinked) {
			respondEphemeral(s, ic, "No username provided and no osu! account linked. Use `/osulink set <username>`.")
			return
		}
		respondEphemeral(s, ic, "Unable to resolve osu! username.")
		return
	}

	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})

	editError := func(text string) {
		_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{Content: &text})
	}

	user, err := r.osuClient.GetUser(username)
	if err != nil || user == nil {
		editError(fmt.Sprintf("Could not load osu! profile for **%s**.", username))
		return
	}

	scores, err := r.osuClient.GetUserScores(user.ID, "best", mode, 5, false)
	if err != nil {
		log.Println("osu GetUserScores (best) error:", err)
		editError("Failed to fetch top scores.")
		return
	}
	if len(scores) == 0 {
		editError(fmt.Sprintf("No top plays found for **%s**.", user.Username))
		return
	}

	embed := buildTopScoresEmbed(user, scores)
	_, _ = s.InteractionResponseEdit(ic.Interaction, &discordgo.WebhookEdit{
		Embeds: &[]*discordgo.MessageEmbed{embed},
	})
}

func (r *Registry) handleOsulink(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	discordID := interactionUserID(ic)
	if discordID == "" {
		respondEphemeral(s, ic, "Unable to identify your Discord account.")
		return
	}

	opts := ic.ApplicationCommandData().Options
	if len(opts) == 0 {
		respondEphemeral(s, ic, "Please specify a subcommand (`set` or `remove`).")
		return
	}

	sub := opts[0]
	switch sub.Name {
	case "set":
		if r.osuLinks == nil {
			respondEphemeral(s, ic, "Link storage is not configured.")
			return
		}
		if len(sub.Options) == 0 {
			respondEphemeral(s, ic, "Please provide a username.")
			return
		}
		username := strings.TrimSpace(sub.Options[0].StringValue())
		if username == "" {
			respondEphemeral(s, ic, "osu! username not found.")
			return
		}

		var osuID int64
		if r.osuClient != nil {
			if profile, err := r.osuClient.GetUser(username); err == nil && profile != nil {
				username = profile.Username
				osuID = profile.ID
			}
		}

		if err := r.osuLinks.Set(discordID, username, osuID); err != nil {
			log.Println("osuLinks Set error:", err)
			respondEphemeral(s, ic, "Could not save your osu! account.")
			return
		}

		respondEphemeral(s, ic, fmt.Sprintf("Linked your Discord account to **%s**.", username))

	case "remove", "unlink":
		if r.osuLinks == nil {
			respondEphemeral(s, ic, "Link storage is not configured.")
			return
		}
		if err := r.osuLinks.Delete(discordID); err != nil {
			log.Println("osuLinks Delete error:", err)
			respondEphemeral(s, ic, "Could not unlink your osu! account.")
			return
		}
		respondEphemeral(s, ic, "Unlinked your osu! account.")
	default:
		respondEphemeral(s, ic, fmt.Sprintf("Unknown subcommand `%s`.", sub.Name))
	}
}
