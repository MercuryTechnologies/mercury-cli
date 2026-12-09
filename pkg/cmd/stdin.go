package cmd

import (
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	"github.com/urfave/cli/v3"
)

// readsPipedData reports whether a command treats piped stdin as YAML/JSON request data.
//
// A command without a request body only gets path and query parameters from stdin, so it
// reads stdin only when a path parameter is still unset. A command whose arguments are all
// on the command line leaves stdin alone. Otherwise a shell loop such as
// `while read id; do mercury statements download "$id"; done < ids.txt` loses every
// remaining line to the first iteration.
func readsPipedData(cmd *cli.Command, bodyType BodyContentType) bool {
	switch bodyType {
	case ApplicationOctetStream:
		return false
	case EmptyBody:
		for _, flag := range cmd.Flags {
			inReq, ok := flag.(requestflag.InRequest)
			if ok && inReq.GetPathParam() != "" && !flag.IsSet() {
				return true
			}
		}
		return false
	default:
		return true
	}
}
