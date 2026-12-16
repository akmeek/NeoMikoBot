# NeoMikoBot
My first discord bot, I used to have it since 2016 but I never did anything with it yet

# Commands added

| Command   | Action |
| -------- | ------- |
| /test  | Answer with yes.    |
| /roll | Roll a dice.     |


# Personnal notes

**main.go**	Starts the bot, loads the configuration (.env), opens the Discord connection, hooks up events, and handles a clean shutdown (Ctrl+C).    It does not know the details of each command (responses or options).

**commands/commands.go**	Serves as a central hub for commands: it collects their definitions (Definitions()) and routes the interaction to the appropriate function (Handle(...)).    It does not contain the business logic for a specific command (such as /test).

**commands/test.go**	Contains only information related to the /test command: its description for Discord and its response function.    It does not handle the bot's main loop or any other commands.

## To add a command

Simple template to add a command

### In commands/(name).go

```
package commands

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

var exampleCommand = &discordgo.ApplicationCommand{
	Name:        "example",
	Description: "do something",
}

func handleExample(s *discordgo.Session, ic *discordgo.InteractionCreate) {
	err := s.InteractionRespond(ic.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "I do something !",
		},
	})
	if err != nil {
		log.Println("error responding to /example:", err)
	}
}
```

### In commands/commands.go

```
var registry = []Command{
	{
		Definition: testCommand,
		Handler:    handleTest,
	},
	{
		Definition: exampleCommand,
		Handler:    handleExample,
	},
    {
        more ....
    }
}
```

# My app is deployed on my server

After a successful change, do the following to apply the changes into the production bot

```
docker compose down
git pull
docker compose up -d --build
```