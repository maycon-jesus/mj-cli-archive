package obsidian

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/maycon-jesus/mj-cli/utils"
	"github.com/maycon-jesus/mj-cli/utils/myIo"
	"github.com/maycon-jesus/mj-cli/utils/obsidian"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var MonthlyCommand = &cobra.Command{
	Use:              "monthly",
	Short:            "Generate Monthly Notes",
	Aliases:          []string{"mo", "month"},
	TraverseChildren: true,
	PreRun:           CommandMonthlyValidadeFlags,
	Run:              runMonthly,
}

func CommandMonthlyValidadeFlags(cmd *cobra.Command, args []string) {
	//date
	date, err := cmd.Flags().GetString("date")
	cobra.CheckErr(err)
	_, err = time.Parse("2006-01-02", date)
	cobra.CheckErr(err)

	// dir
	outputDir := utils.ViperGetStringVariablesResolved("OBSIDIAN.BULLET_JOURNAL.MONTHLY_DIR")
	if outputDir == "" {
		cobra.CheckErr(errors.New("OBSIDIAN.BULLET_JOURNAL.MONTHLY_DIR is not set. Please set it in your config file or use --dir flag"))
	}
}

func GetCommandMonthly() *cobra.Command {
	todayDate := time.Now().Format("2006-01-02")
	MonthlyCommand.Flags().String("date", todayDate, "Date in format YYYY-MM-DD. If not provided, today's date will be used.\n")

	MonthlyCommand.Flags().String("template", "", "Path to the template file. If not provided, the default template will be used.")
	viper.BindPFlag("OBSIDIAN.BULLET_JOURNAL.MONTHLY_TEMPLATE_PATH", MonthlyCommand.Flags().Lookup("template"))

	MonthlyCommand.Flags().String("dir", "", "Directory to create the note. If not provided, the current directory will be used.")
	viper.BindPFlag("OBSIDIAN.BULLET_JOURNAL.MONTHLY_DIR", MonthlyCommand.Flags().Lookup("dir"))

	MonthlyCommand.Flags().Int("quantity", 1, "Generate the next n weeks. If not provided, the current day will be used.")
	MonthlyCommand.Flags().Bool("soft", false, "Not generate error if file exists.")
	return MonthlyCommand
}

func createMonthlyFile(soft bool, date time.Time, fileContent []byte, outputDir string) {
	fileContent = []byte(obsidian.DateReplacer(string(fileContent), date))

	monthName := utils.GetMonthName(date.Month())
	monthNum := fmt.Sprintf("%02d", date.Month())

	outputPath := filepath.Join(outputDir, monthNum+" - "+monthName+".md")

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

func runMonthly(cmd *cobra.Command, args []string) {
	date, _ := cmd.Flags().GetString("date")
	dateTime, _ := time.Parse("2006-01-02", date)
	nextDays, _ := cmd.Flags().GetInt("quantity")
	soft, _ := cmd.Flags().GetBool("soft")

	templatePath := utils.ViperGetStringVariablesResolved("OBSIDIAN.BULLET_JOURNAL.MONTHLY_TEMPLATE_PATH")
	outputDir := utils.ViperGetStringVariablesResolved("OBSIDIAN.BULLET_JOURNAL.MONTHLY_DIR")

	fileContent := []byte("")

	if templatePath != "" {
		content, err := os.ReadFile(templatePath)
		cobra.CheckErr(err)
		fileContent = content
	}

	for range nextDays {
		resolvedOutputDir := obsidian.DateReplacer(outputDir, dateTime)
		fmt.Println(resolvedOutputDir)
		createMonthlyFile(soft, dateTime, fileContent, resolvedOutputDir)
		dateTime = dateTime.AddDate(0, 1, 0)
	}
}
