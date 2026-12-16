package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"

	"go-discord-bot/commands"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment variables:", err)
	}
	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("missing DISCORD_TOKEN")
	}
	guildID := os.Getenv("GUILD_ID")
	if guildID == "" {
		log.Fatal("missing GUILD_ID")
	}

	sess, err := discordgo.New("Bot " + token)
	if err != nil {
		fmt.Println("error creating Discord session: ", err)
		return
	}

	sess.Identify.Intents = discordgo.IntentsAllWithoutPrivileged

	sess.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil || m.Author.ID == s.State.User.ID {
			return
		}

		if m.Content == "quoi" {
			if _, err := s.ChannelMessageSend(m.ChannelID, "feur"); err != nil {
				log.Println("error sending message:", err)
			}
		}
	})

	sess.AddHandler(func(s *discordgo.Session, ic *discordgo.InteractionCreate) {
		commands.Handle(s, ic)
	})

	err = sess.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	fmt.Println("Bot is online")

	registeredCmds, err := sess.ApplicationCommandBulkOverwrite(sess.State.User.ID, guildID, commands.Definitions())
	if err != nil {
		log.Fatalf("Cannot bulk overwrite commands: %v", err)
	}
	log.Printf("Registered %d commands", len(registeredCmds))

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}
