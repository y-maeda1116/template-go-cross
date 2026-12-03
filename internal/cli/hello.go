package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/y-maeda1116/template-go-cross/internal/core"
)

// sayHelloFunc はあいさつ生成処理。テストで差し替えられるようにしている。
type sayHelloFunc func(name string) (string, error)

func NewHelloCommand() *cobra.Command {
	return newHelloCommand(core.NewService().SayHello)
}

func newHelloCommand(sayHello sayHelloFunc) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "hello",
		Short: "Say hello",
		// 実行時エラーでは使い方を表示しない（エラーは cobra が標準エラーに出す）
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if name == "" {
				name = "World"
			}
			msg, err := sayHello(name)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), msg)
			return err
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name to greet")

	return cmd
}
