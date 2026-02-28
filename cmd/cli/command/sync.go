package command

import (
	"github.com/spf13/cobra"
	"github.com/yuminekosan/sglauncher.git/internal/app"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "sync",
	Long:  `проверяет рантайм, скачивает свежий манифест, сравнивает с локальным, проверяет моды и синхронизирует файлы`,
	Run:   func(cmd *cobra.Command, args []string) {
		orchestrator := app.NewOrchestrator()
		orchestrator.Sync()
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
