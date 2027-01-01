package main

import (
	"context"
	"fmt"

	"github.com/windgatesh/server/server"
)

func manageAdmins(ctx context.Context, admins *server.Admins, args []string) error {
	if len(args) == 2 && args[0] == "add" {
		return admins.Add(ctx, args[1])
	}

	if len(args) == 2 && args[0] == "remove" {
		return admins.Remove(ctx, args[1])
	}

	if len(args) != 1 || args[0] != "list" {
		return errUsage
	}

	names, err := admins.List(ctx)

	if err != nil {
		return err
	}

	for _, name := range names {
		fmt.Println(name)
	}

	return nil
}
