package commands

import (
	"go-discord-bot/osu"
	"strings"

	"github.com/bwmarrin/discordgo"
)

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

type Command struct {
	Definition *discordgo.ApplicationCommand
	Handler    func(s *discordgo.Session, ic *discordgo.InteractionCreate)
}

type Registry struct {
	osuClient *osu.Client
	osuLinks  *osu.LinkStore
	byName    map[string]Command
}

func NewRegistry(osuClient *osu.Client, osuLinks *osu.LinkStore) *Registry {
	r := &Registry{
		osuClient: osuClient,
		osuLinks:  osuLinks,
	}
	r.byName = buildIndex(r.entries())
	return r
}

func (r *Registry) entries() []Command {
	return []Command{
		{
			Definition: testCommand,
			Handler: func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
				handleTest(s, ic)
			},
		},
		{
			Definition: rollCommand,
			Handler: func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
				handleRoll(s, ic)
			},
		},
		{
			Definition: osuprofileCommand,
			Handler:    r.handleOsuprofile,
		},
		{
			Definition: whoamiCommand,
			Handler:    r.handleWhoami,
		},
		{
			Definition: osumapCommand,
			Handler:    r.handleOsumap,
		},
		{
			Definition: osulinkCommand,
			Handler:    r.handleOsulink,
		},
		{
			Definition: osumeCommand,
			Handler:    r.handleOsume,
		},
		{
			Definition: xivcreateeventCommand,
			Handler: func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
				handleXivcreateevent(s, ic)
			},
		},
	}
}

func buildIndex(entries []Command) map[string]Command {
	idx := make(map[string]Command, len(entries))
	for _, entry := range entries {
		if entry.Definition != nil {
			idx[entry.Definition.Name] = entry
		}
	}
	return idx
}

func (r *Registry) Definitions() []*discordgo.ApplicationCommand {
	entries := r.entries()
	defs := make([]*discordgo.ApplicationCommand, 0, len(entries))
	for _, entry := range entries {
		defs = append(defs, entry.Definition)
	}
	return defs
}

func (r *Registry) Dispatch(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	if ic.Type != discordgo.InteractionApplicationCommand {
		return
	}
	name := ic.ApplicationCommandData().Name
	cmd, ok := r.byName[name]
	if !ok {
		return
	}
	cmd.Handler(s, ic)
}

func respondEphemeral(s *discordgo.Session, ic *discordgo.InteractionCreate, content string) {
	_ = s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
