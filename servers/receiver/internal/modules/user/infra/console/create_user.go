package userConsole

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/cobra"

	"slogger/internal/modules/user/internal/parameters"
	"slogger/pkg/foundation/console"
)

type createUserInput struct {
	FirstName string  `validate:"required,min=1,max=255"`
	LastName  *string `validate:"omitempty,max=255"`
	Email     string  `validate:"required,email,max=255"`
	Password  string  `validate:"required,min=8,max=10"`
}

func (c *Commands) newCreateUserCommand() *cobra.Command {
	var firstName string
	var lastName string
	var email string
	var password string

	cmd := &cobra.Command{
		Use:   "user:create",
		Short: "Create a user",
		RunE: func(cmd *cobra.Command, args []string) error {
			reader := bufio.NewReader(cmd.InOrStdin())

			if !cmd.Flags().Changed("first-name") {
				value, err := console.Prompt(reader, cmd.OutOrStdout(), "First name *")
				if err != nil {
					return err
				}
				firstName = value
			}

			if !cmd.Flags().Changed("last-name") {
				value, err := console.Prompt(reader, cmd.OutOrStdout(), "Last name")
				if err != nil {
					return err
				}
				lastName = value
			}

			if !cmd.Flags().Changed("email") {
				value, err := console.Prompt(reader, cmd.OutOrStdout(), "Email *")
				if err != nil {
					return err
				}
				email = value
			}

			if !cmd.Flags().Changed("password") {
				value, err := console.PromptSecret(cmd.InOrStdin(), reader, cmd.OutOrStdout(), "Password [8-10] *")
				if err != nil {
					return err
				}
				password = value
			}

			firstName = strings.TrimSpace(firstName)
			email = strings.TrimSpace(email)
			lastName = strings.TrimSpace(lastName)

			var lastNamePtr *string
			if lastName != "" {
				lastNamePtr = &lastName
			}

			input := createUserInput{
				FirstName: firstName,
				LastName:  lastNamePtr,
				Email:     email,
				Password:  password,
			}

			validate := validator.New()
			if err := validate.Struct(input); err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}

			user, err := c.createUserByAdminUseCase.Handle(
				cmd.Context(),
				parameters.NewCreateUserParams(
					input.FirstName,
					input.LastName,
					input.Email,
					input.Password,
				),
			)

			if err != nil {
				return err
			}

			return console.WriteTable(
				cmd.OutOrStdout(),
				[]string{"id", "email"},
				[][]string{
					{
						strconv.Itoa(user.Id()),
						user.Email(),
					},
				},
			)
		},
	}

	cmd.Flags().StringVar(&firstName, "first-name", "", "First name")
	cmd.Flags().StringVar(&lastName, "last-name", "", "Last name")
	cmd.Flags().StringVar(&email, "email", "", "Email address")
	cmd.Flags().StringVar(&password, "password", "", "Password (8-10 chars)")

	return cmd
}
