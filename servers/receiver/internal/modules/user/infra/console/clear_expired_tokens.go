package userConsole

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (c *Commands) newClearExpiredTokensCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "user:tokens:clear",
		Short: "Delete user sessions that have gone past their idle window",
		RunE: func(cmd *cobra.Command, args []string) error {
			deleted, err := c.deleteExpiredUserTokensAction.Handle(cmd.Context())

			if err != nil {
				return err
			}

			_, writeErr := fmt.Fprintf(cmd.OutOrStdout(), "%d expired sessions deleted\n", deleted)

			return writeErr
		},
	}
}
