package cli

import (
	"errors"
	"fmt"
	"io"
)

const version = "0.1.0-dev"

var errUsage = errors.New("usage: truple <version|help>")

func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		_, err := fmt.Fprintln(stdout, "TRUPLE: Trust Nothing. Verify Everything.\nUsage: truple <version|help>")
		return err
	}

	switch args[0] {
	case "version":
		if len(args) != 1 {
			return errUsage
		}
		_, err := fmt.Fprintln(stdout, version)
		return err
	default:
		return errUsage
	}
}
