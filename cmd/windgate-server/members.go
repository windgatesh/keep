package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/windgatesh/server/server"
)

func manageMembers(ctx context.Context, members *server.Members, args []string) error {
	if len(args) == 2 && args[0] == "remove" {
		return members.Remove(ctx, args[1])
	}

	if len(args) == 3 && args[0] == "role" {
		return members.SetRole(ctx, args[1], args[2])
	}

	if len(args) != 1 || args[0] != "list" {
		return errUsage
	}

	list, err := members.List(ctx)

	if err != nil {
		return err
	}

	table := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	for _, member := range list {
		fmt.Fprintf(table, "%s\t%s\t%s\t%q\t%q\n", member.ID, member.Provider, member.Role, member.Name, member.Email)
	}

	return table.Flush()
}
