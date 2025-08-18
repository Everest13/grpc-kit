package cmd

import (
	"fmt"
	"github.com/Everest13/grpc-gen-kit/internal"

	"github.com/spf13/cobra"
)

var protoDirs string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Инициализировать проект",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Init запущен с протодиректориями:", protoDirs)
		internal.Generate()
	},
}

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().StringVar(&protoDirs, "protodirs", "", "Директория с proto файлами")
}
