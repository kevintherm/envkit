package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/kevintherm/envkit/core/usecase"
	"github.com/kevintherm/envkit/modules/ftpsrv"
	"github.com/spf13/cobra"
)

const ftpRestart = "Restart pure-ftpd or ftp-srv to apply the change."

func ftpCommand(ftp usecase.FTP) *cobra.Command {
	root := &cobra.Command{Use: "ftp", Short: "Manage the virtual users of pure-ftpd and ftp-srv"}
	user := &cobra.Command{Use: "user", Short: "Add, remove and list FTP users"}
	add := &cobra.Command{
		Use:   "add <user> <directory>",
		Short: "Read a password from stdin and add or replace an FTP user confined to <directory>",
		Args:  arguments(2, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// stdin keeps the password out of shell history and the process list.
			line, err := bufio.NewReader(io.LimitReader(cmd.InOrStdin(), 4096)).ReadString('\n')
			if err != nil && err != io.EOF {
				return err
			}
			if err := ftp.Add(cmd.Context(), args[0], args[1], strings.TrimRight(line, "\r\n")); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.ErrOrStderr(), ftpRestart)
			return err
		},
	}
	rm := &cobra.Command{Use: "rm <user>", Args: arguments(1, 1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := ftp.Remove(cmd.Context(), args[0]); err != nil {
			return err
		}
		_, err := fmt.Fprintln(cmd.ErrOrStderr(), ftpRestart)
		return err
	}}
	var jsonList bool
	list := &cobra.Command{Use: "list", Args: arguments(0, 0), RunE: func(cmd *cobra.Command, _ []string) error {
		accounts, err := ftp.Accounts(cmd.Context())
		if err != nil {
			return err
		}
		type row struct {
			User string `json:"user"`
			Dir  string `json:"dir"`
		}
		rows := make([]row, len(accounts))
		for i, a := range accounts {
			rows[i] = row{a.User, a.Dir}
		}
		if jsonList {
			return writeJSON(cmd.OutOrStdout(), rows)
		}
		return table(cmd.OutOrStdout(), "USER\tDIRECTORY", func(out io.Writer) {
			for _, r := range rows {
				fmt.Fprintf(out, "%s\t%s\n", r.User, r.Dir)
			}
		})
	}}
	list.Flags().BoolVar(&jsonList, "json", false, "Print JSON")
	user.AddCommand(add, rm, list)
	root.AddCommand(user)
	return root
}

func ftpWorker(admin Admin) *cobra.Command {
	return &cobra.Command{
		Use: ftpsrv.WorkerCommand + " <config>", Hidden: true, Args: arguments(1, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return admin.ServeFTP(cmd.Context(), args[0])
		},
	}
}
