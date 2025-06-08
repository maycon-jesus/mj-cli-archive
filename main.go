package main

import (
	"fmt"
	"os"

	"github.com/maycon-jesus/mj-cli/commands"
	"github.com/maycon-jesus/mj-cli/utils"
)

func main() {
	utils.LoadViper()
	//vault := obsidian.NewVault("/mnt/c/Users/conta/OneDrive/Documentos/notes")
	//vault.LoadAllFiles()
	//
	//note := vault.GetNote("00 - MOCs/99 - Meta/02 - Tags/book.md")
	//note.AddProperty("teste-escrita", []string{"aaa"}, obsidian.FilePropertyMetadata{})
	//note.WriteFile()
	rootCmd := commands.GetCommandRoot()
	//err := doc.GenMarkdownTree(rootCmd, "./docs")
	//if err != nil {
	//	log.Fatal(err)
	//}

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
