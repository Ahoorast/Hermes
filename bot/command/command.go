package command

import "github.com/go-telegram/bot/models"


// Command is an enum-style type for bot commands.
type Command string

const (
    AddLink  Command = "addlink"
    GetLinks Command = "getlinks"
)

// All returns supported commands and their descriptions.
func All() []models.BotCommand {
	ret := []models.BotCommand{
		{
			Command: string(AddLink),
			Description: "Add a new link to the list",
		},
		{
			Command: string(GetLinks),
			Description: "Get all saved links",
		},
	}
	return ret
}

// Prefix builds the "/command" form for matching against message text.
func Prefix(c Command) string {
    return "/" + string(c)
}


