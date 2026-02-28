package command

import (
	"github.com/spf13/cobra"
	"github.com/yuminekosan/sglauncher.git/internal/app"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "HealthCheck",
	Long:  `Проверяет есть ли рантайм, верная ли его версия, есть ли манифест, есть ли интернет, повреждены ли файлы.`,
	Run:   func(cmd *cobra.Command, args []string) {
		orchestrator := app.NewOrchestrator()
		orchestrator.Doctor()
	},
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}
