package obsidian

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/maycon-jesus/mj-cli/utils"
	"github.com/maycon-jesus/mj-cli/utils/myIo"
	"github.com/maycon-jesus/mj-cli/utils/obsidian"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var WeeklyCommand = &cobra.Command{
	Use:              "weekly",
	Short:            "Generate Weekly Notes",
	Aliases:          []string{"wk", "week"},
	TraverseChildren: true,
	PreRun:           CommandWeeklyValidadeFlags,
	Run:              runWeekly,
}

func CommandWeeklyValidadeFlags(cmd *cobra.Command, args []string) {
	vaultDir, err := cmd.Flags().GetString("vault-dir")
	cobra.CheckErr(err)

	//date
	date, err := cmd.Flags().GetString("date")
	cobra.CheckErr(err)
	dateTime, err := time.Parse("2006-01-02", date)
	cobra.CheckErr(err)

	//dir
	outputDir, err := cmd.Flags().GetString("dir")
	cobra.CheckErr(err)
	outputDirNormalized, err := utils.NormalizePath(vaultDir, outputDir)
	cobra.CheckErr(err)
	err = cmd.Flags().Lookup("dir").Value.Set(outputDirNormalized)
	cobra.CheckErr(err)

	//template
	templatePath, err := cmd.Flags().GetString("template")
	cobra.CheckErr(err)
	if templatePath != "" {
		templatePathNormalized, err := utils.NormalizePath(vaultDir, templatePath)
		cobra.CheckErr(err)
		templatePathResolved := obsidian.DateReplacer(templatePathNormalized, dateTime)
		templatePathExists := myIo.FileExists(templatePathResolved)
		if !templatePathExists {
			cobra.CheckErr(errors.New("Template does not exist: " + templatePathResolved))
		}
		err = cmd.Flags().Lookup("template").Value.Set(templatePathResolved)
	}
}

func GetCommandWeekly() *cobra.Command {
	todayDate := time.Now().Format("2006-01-02")
	WeeklyCommand.Flags().String("date", todayDate, "Date in format YYYY-MM-DD. If not provided, today's date will be used.\n")

	WeeklyCommand.Flags().String("template", "", "Path to the template file. If not provided, the default template will be used.")
	viper.BindPFlag("OBSIDIAN_BULLET_JOURNAL_WEEKLY_TEMPLATE_PATH", WeeklyCommand.Flags().Lookup("template"))

	WeeklyCommand.Flags().String("dir", "", "Directory to create the note. If not provided, the current directory will be used.")
	viper.BindPFlag("OBSIDIAN_BULLET_JOURNAL_WEEKLY_DIR", WeeklyCommand.Flags().Lookup("dir"))

	WeeklyCommand.Flags().Int("quantity", 1, "Generate the next n weeks. If not provided, the current day will be used.")
	WeeklyCommand.Flags().Bool("soft", false, "Not generate error if file exists.")

	return WeeklyCommand
}

func createWeeklyFile(soft bool, date time.Time, fileContent []byte, outputDir string) {
	fileContent = []byte(obsidian.DateReplacer(string(fileContent), date))

	_, weekN := date.ISOWeek()

	outputPath := filepath.Join(outputDir, "Semana "+strconv.Itoa(weekN)+".md")

	if myIo.FileExists(outputPath) {
		if soft {
			fmt.Println("File already exists: " + outputPath)
			return
		}
		cobra.CheckErr(errors.New("File already exists: " + outputPath))
	}

	err := os.MkdirAll(outputDir, 0755)
	cobra.CheckErr(err)

	err = os.WriteFile(outputPath, fileContent, 0644)
	cobra.CheckErr(err)
}

func runWeekly(cmd *cobra.Command, args []string) {
	date, _ := cmd.Flags().GetString("date")
	dateTime, _ := time.Parse("2006-01-02", date)
	templatePath, _ := cmd.Flags().GetString("template")
	outputDir, _ := cmd.Flags().GetString("dir")
	nextDays, _ := cmd.Flags().GetInt("quantity")
	soft, _ := cmd.Flags().GetBool("soft")

	fileContent := []byte("")

	if templatePath != "" {
		content, err := os.ReadFile(templatePath)
		cobra.CheckErr(err)
		fileContent = content
	}

	correctionFactor := int(dateTime.Weekday()) * -1
	dateTime = dateTime.AddDate(0, 0, correctionFactor)

	for range nextDays {
		weeklyDates := ""
		for i := 0; i < 7; i++ {
			if i > 0 {
				weeklyDates += " | "
			}
			weeklyDates += fmt.Sprintf("[[../03 - Diários/%s|%s]]", dateTime.Format("2006-01-02"), dateTime.Format("02/01"))
			dateTime = dateTime.AddDate(0, 0, 1)
		}

		resolvedOutputDir := obsidian.DateReplacer(outputDir, dateTime)
		nFileContent := bytes.ReplaceAll(fileContent, []byte("{{WEEKLY_DATES}}"), []byte(weeklyDates))
		createWeeklyFile(soft, dateTime, nFileContent, resolvedOutputDir)
	}
}
