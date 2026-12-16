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