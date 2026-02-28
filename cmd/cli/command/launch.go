package command

import (
	"github.com/spf13/cobra"
	"github.com/yuminekosan/sglauncher.git/internal/app"
)

var launchCmd = &cobra.Command{
	Use:   "launch",
	Short: "Starting Minecraft",
	Long:  `Проверяет, что сборка синхронизирована, формирует JVM аргументы, запускает процесс                     .`,
	Run: func(cmd *cobra.Command, args []string) {
		orchestrator := app.NewOrchestrator()
		orchestrator.Launch()
	},
}

func init() {
	rootCmd.AddCommand(launchCmd)
}
