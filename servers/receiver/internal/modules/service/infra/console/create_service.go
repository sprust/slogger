package serviceConsole

import (
	"bufio"
	"errors"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"slogger/internal/modules/service/internal/parameters"
	"slogger/pkg/foundation/console"
)

func (c *Commands) newCreateServiceCommand() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "service:create",
		Short: "Create a service",
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(cmd.InOrStdin())

			if !cmd.Flags().Changed("name") {
				value, err := console.Prompt(reader, cmd.OutOrStdout(), "Name *")
				if err != nil {
					return err
				}
				name = value
			}

			name = strings.TrimSpace(name)
			if name == "" {
				return errors.New("Name * is required")
			}

			service, err := c.createServiceByAdminUseCase.Handle(
				cmd.Context(),
				parameters.NewCreateServiceByAdminParams(name),
			)

			if err != nil {
				return err
			}

			return console.WriteTable(
				cmd.OutOrStdout(),
				[]string{"id", "token"},
				[][]string{
					{
						strconv.Itoa(service.Id()),
						service.ApiToken(),
					},
				},
			)
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Service name")

	return cmd
}
