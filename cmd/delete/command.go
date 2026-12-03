package delete

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/previousnext/tl-go/internal/db"
)

func NewCommand(r func() db.TimeEntriesInterface) *cobra.Command {
	cmd := &cobra.Command{
		Use:                   "delete <id>",
		Args:                  cobra.ExactArgs(1),
		DisableFlagsInUseLine: true,
		Short:                 "Delete a time entry",
		Long:                  "Delete a time entry by its ID.",
		Example: `  # Delete a time entry with ID 123
  tl delete 123`,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseUint(args[0], 10, strconv.IntSize)
			if err != nil {
				return fmt.Errorf("time entry ID must be a positive integer: %s", args[0])
			}
			err = r().DeleteTimeEntry(uint(id))
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Deleted time entry with ID %d\n", id)
			return nil
		},
	}
	return cmd
}
