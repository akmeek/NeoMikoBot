package main

import (
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"go-discord-bot/commands"
	"go-discord-bot/osu"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("missing DISCORD_TOKEN")
	}

	guildID := os.Getenv("GUILD_ID") // "" en prod (global), ID du serveur en dev

	var osuClient *osu.Client
	osuClientID := os.Getenv("OSU_CLIENT_ID")
	osuClientSecret := os.Getenv("OSU_CLIENT_SECRET")
	if osuClientID != "" && osuClientSecret != "" {
		osuClient = osu.NewClient(osuClientID, osuClientSecret)
	} else {
		log.Println("warning: OSU_CLIENT_ID or OSU_CLIENT_SECRET missing, osu commands will be disabled")
	}

	sess, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal("error creating discord session:", err)
	}

	sess.Identify.Intents = discordgo.IntentsGuilds |
		discordgo.IntentsGuildMessages |
		discordgo.IntentsMessageContent

	osuLinks, err := osu.NewLinkStore("data/osu_links.json")
	if err != nil {
		log.Fatal("osu link store:", err)
	}

	reg := commands.NewRegistry(osuClient, osuLinks)

	sess.AddHandler(func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
		reg.Dispatch(s, ic)
	})

	sess.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.Bot {
			return
		}
		if strings.ToLower(m.Content) == "quoi" {
			_, _ = s.ChannelMessageSend(m.ChannelID, "feur")
		}

		if m.Content == "oe" {
			_, _ = s.ChannelMessageSend(m.ChannelID, "oeoeoe")
		}

		if m.Content == "6" {
			_, _ = s.ChannelMessageSend(m.ChannelID, "7")
		}
	})

	if err := sess.Open(); err != nil {
		log.Fatal("error opening session:", err)
	}
	defer sess.Close()

	appID := sess.State.User.ID
	if _, err := sess.ApplicationCommandBulkOverwrite(appID, guildID, reg.Definitions()); err != nil {
		log.Fatal("error registering commands:", err)
	}

	log.Println("Bot is running.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-stop
}
