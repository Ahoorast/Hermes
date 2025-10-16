package command

// Command is an enum-style type for bot commands.
type Command string

const (
    AddLink  Command = "addlink"
    GetLinks Command = "getlinks"
)

// All returns supported commands and their descriptions.
func All() map[Command]string {
    return map[Command]string{
        AddLink:  "Add a new link to the list",
        GetLinks: "Get all saved links",
    }
}

// Prefix builds the "/command" form for matching against message text.
func Prefix(c Command) string {
    return "/" + string(c)
}


