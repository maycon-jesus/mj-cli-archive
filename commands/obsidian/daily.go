package obsidian

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/maycon-jesus/mj-cli/utils"
	"github.com/maycon-jesus/mj-cli/utils/myIo"
	"github.com/maycon-jesus/mj-cli/utils/obsidian"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var DailyCommand = &cobra.Command{
	Use:              "daily",
	Short:            "Generate Daily Notes",
	Args:             cobra.NoArgs,
	PreRun:           CommandDailyValidadeFlags,
	Run:              runDaily,
	TraverseChildren: true,
}

func CommandDailyValidadeFlags(cmd *cobra.Command, args []string) {
	//date
	date, err := cmd.Flags().GetString("date")
	cobra.CheckErr(err)
	_, err = time.Parse("2006-01-02", date)
	cobra.CheckErr(err)

	// dir
	outputDir := utils.ViperGetStringVariablesResolved("OBSIDIAN_BULLET_JOURNAL_DAILY_DIR")
	if outputDir == "" {
		cobra.CheckErr(errors.New("OBSIDIAN_BULLET_JOURNAL_DAILY_DIR is not set. Please set it in your config file or use --dir flag"))
	}

	//template
	// TODO: validate template path exists
	// templatePath := utils.ViperGetStringVariablesResolved("OBSIDIAN_BULLET_JOURNAL_DAILY_TEMPLATE_PATH")
	// if templatePath == "" {
	// 	cobra.CheckErr(errors.New("OBSIDIAN_BULLET_JOURNAL_DAILY_TEMPLATE_PATH is not set. Please set it in your config file or use --template flag"))
	// }
}

func GetCommandDaily() *cobra.Command {
	todayDate := time.Now().Format("2006-01-02")
	DailyCommand.Flags().String("date", todayDate, "Date in format YYYY-MM-DD. If not provided, today's date will be used.\n")

	DailyCommand.Flags().String("template", "", "Path to the template file. If not provided, the default template will be used.")
	viper.BindPFlag("OBSIDIAN_BULLET_JOURNAL_DAILY_TEMPLATE_PATH", DailyCommand.Flags().Lookup("template"))

	DailyCommand.Flags().String("dir", "", "Directory to create the note. If not provided, the current directory will be used.")
	viper.BindPFlag("OBSIDIAN_BULLET_JOURNAL_DAILY_DIR", DailyCommand.Flags().Lookup("dir"))

	DailyCommand.Flags().Int("quantity", 1, "Generate the next n days. If not provided, the current day will be used.")
	DailyCommand.Flags().Bool("soft", false, "Not generate error if file exists.")

	return DailyCommand
}

func createDailyFile(soft bool, date time.Time, fileContent []byte, outputDir string) {
	fileContent = []byte(obsidian.DateReplacer(string(fileContent), date))

	outputPath := filepath.Join(outputDir, date.Format("2006-01-02")+".md")
	if myIo.FileExists(outputPath) {
		if soft {
			return
		}
		cobra.CheckErr(errors.New("File already exists: " + outputPath))
	}

	err := os.MkdirAll(outputDir, 0755)
	cobra.CheckErr(err)

	err = os.WriteFile(outputPath, fileContent, 0644)
	cobra.CheckErr(err)
}

func runDaily(cmd *cobra.Command, args []string) {
	date, _ := cmd.Flags().GetString("date")
	dateTime, _ := time.Parse("2006-01-02", date)
	nextDays, _ := cmd.Flags().GetInt("quantity")
	soft, _ := cmd.Flags().GetBool("soft")

	templatePath := utils.ViperGetStringVariablesResolved("OBSIDIAN_BULLET_JOURNAL_DAILY_TEMPLATE_PATH")
	outputDir := utils.ViperGetStringVariablesResolved("OBSIDIAN_BULLET_JOURNAL_DAILY_DIR")

	fileContent := []byte("")

	if templatePath != "" {
		content, err := os.ReadFile(templatePath)
		cobra.CheckErr(err)
		fileContent = content
	}

	for range nextDays {
		resolvedOutputDir := obsidian.DateReplacer(outputDir, dateTime)
		createDailyFile(soft, dateTime, fileContent, resolvedOutputDir)
		dateTime = dateTime.AddDate(0, 0, 1)
	}

}
