package botx

// Command is an enum-style type for bot commands.
type Command string

const (
    CommandAddLink  Command = "addlink"
    CommandGetLinks Command = "getlinks"
)

// AllCommands returns supported commands and their descriptions.
func AllCommands() map[Command]string {
    return map[Command]string{
        CommandAddLink:  "Add a new link to the list",
        CommandGetLinks: "Get all saved links",
    }
}

// Prefix builds the "/command" form for matching against message text.
func Prefix(c Command) string {
    return "/" + string(c)
}


