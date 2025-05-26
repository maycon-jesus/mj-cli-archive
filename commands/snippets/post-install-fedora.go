package snippets

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/maycon-jesus/mj-cli/utils/terminal"
	"github.com/spf13/cobra"
)

var PackagesRpm = []string{
	"gnome-shell-extension-gsconnect",
	"gnome-tweaks",
	"code",
	"fish",
	"make",
	"fastfetch",
}

var PackagesRpmDownload = []string{
	"https://dl.google.com/linux/direct/google-chrome-stable_current_x86_64.rpm",
	"https://downloads.1password.com/linux/rpm/stable/x86_64/1password-latest.rpm",
	"https://desktop.docker.com/linux/main/amd64/docker-desktop-x86_64.rpm",
}

var PackagesFlatpak = []string{
	"com.discordapp.Discord",
	"io.missioncenter.MissionCenter",
	"com.spotify.Client",
	"md.obsidian.Obsidian",
	"io.github.flattool.Warehouse",
	"org.gnome.Extensions",
	"com.mattjakeman.ExtensionManager",
	"com.surfshark.Surfshark",
	"org.gnome.Mahjongg",
	"org.telegram.desktop",
	"io.github.fabrialberio.pinapp",
}

var NerdFonts = []string{
	"Hack",
	"FiraCode",
	"Ubuntu",
	"UbuntuMono",
	"UbuntuSans",
	"JetBrainsMono",
}

var AppImageDir = "Apps"
var BinsDir = "bins"

//go:embed gitconfig.txt
var gitConfigData []byte

//go:embed sshconfig.txt
var sshConfigData []byte

//go:embed 1password-config.txt
var onePasswordConfigData []byte

//go:embed fish-config.txt
var fishConfigData []byte

//go:embed eza-theme.txt
var ezaThemeData []byte

//go:embed fastfetch-config.txt
var fastfetchConfigData []byte

//go:embed starship-config.txt
var starshipConfigData []byte

var PostInstallFedoraCommand = &cobra.Command{
	Use: "post-install-fedora",
	Run: RunPostInstallFedoraCommand,
}

func GetPostInstallFedoraCommand() *cobra.Command {
	return PostInstallFedoraCommand
}

var terminalOptions = terminal.RunCommandOptions{
	Debug: true,
}

func printGroupName(groupName string) {
	fmt.Println("====[" + groupName + "]====")
}

func printGroupCommand(cmd string) {
	fmt.Println("==> " + cmd)
}

func execCommandsGroup(groupName string, commands []string) {
	printGroupName(groupName)
	for _, command := range commands {
		printGroupCommand("Executando o comando: " + command)
		err := terminal.RunCommandRealtime(command, terminalOptions)
		if err != nil {
			printGroupCommand("Erro ao executar o comando")
			cobra.CheckErr(err)
			return
		}
	}
}

func RunPostInstallFedoraCommand(cmd *cobra.Command, args []string) {
	tmpDir, _ := os.MkdirTemp(os.TempDir(), "mj-cli-")
	homeDir, _ := os.UserHomeDir()
	//defer func() {
	//	_ = os.RemoveAll(tmpDir)
	//}()

	// Atualizando o sistema
	execCommandsGroup("ATUALIZANDO O SISTEMA", []string{
		"sudo dnf update -y",
		"flatpak update -y",
	})

	// Atualizando o sistema
	reader, writer := io.Pipe()
	go func() {
		defer writer.Close()
		writer.Write([]byte("[code]\nname=Visual Studio Code\nbaseurl=https://packages.microsoft.com/yumrepos/vscode\nenabled=1\nautorefresh=1\ntype=rpm-md\ngpgcheck=1\ngpgkey=https://packages.microsoft.com/keys/microsoft.asc"))
	}()
	terminalOptions.Stdin = reader
	execCommandsGroup("CONFIGURANDO REPOSITÓRIOS -> VsCode", []string{
		"sudo tee /etc/yum.repos.d/vscode.repo",
	})
	terminalOptions.Stdin = os.Stdin

	execCommandsGroup("CONFIGURANDO REPOSITÓRIOS -> Docker", []string{
		"sudo dnf -y install dnf-plugins-core",
		"sudo dnf-3 config-manager --add-repo https://download.docker.com/linux/fedora/docker-ce.repo",
	})

	rpmPackagesFormated := strings.Join(PackagesRpm, " ")
	execCommandsGroup("INSTALANDO PACOTES RPM", []string{
		fmt.Sprintf("sudo dnf install -y %s", rpmPackagesFormated),
	})

	cmdsDownloadAndInstallRpm := []string{}
	for _, packageUrl := range PackagesRpmDownload {
		cmd := fmt.Sprintf("wget %s -O %s/package.rpm", packageUrl, tmpDir)
		cmdsDownloadAndInstallRpm = append(cmdsDownloadAndInstallRpm, cmd)
		cmdsDownloadAndInstallRpm = append(cmdsDownloadAndInstallRpm, "sudo dnf install -y "+tmpDir+"/package.rpm")
		cmdsDownloadAndInstallRpm = append(cmdsDownloadAndInstallRpm, "rm -rf "+tmpDir+"/package.rpm")
	}
	execCommandsGroup("BAIXANDO E INSTALANDO PACOTES RPM", cmdsDownloadAndInstallRpm)

	cmdsDownloadFlatpaks := []string{}
	for _, packageId := range PackagesFlatpak {
		cmd := fmt.Sprintf("flatpak install -y flathub %s", packageId)
		cmdsDownloadFlatpaks = append(cmdsDownloadFlatpaks, cmd)
	}
	execCommandsGroup("INSTALANDO PACOTES FLATPAK", cmdsDownloadFlatpaks)

	toolboxVersion := "jetbrains-toolbox-2.6.2.41321"
	execCommandsGroup("INSTALANDO JETBRAINS TOOLBOX", []string{
		fmt.Sprintf("wget https://download-cdn.jetbrains.com/toolbox/%s.tar.gz -O %s/toolbox.tar.gz", toolboxVersion, tmpDir),
		fmt.Sprintf("tar -xf %s/toolbox.tar.gz -C %s", tmpDir, tmpDir),
		fmt.Sprintf("mkdir -p %s/%s", homeDir, AppImageDir),
		fmt.Sprintf("mv %s/%s/jetbrains-toolbox %s/%s", tmpDir, toolboxVersion, homeDir, AppImageDir),
		fmt.Sprintf("rm -rf %s/toolbox.tar.gz %s/%s", tmpDir, tmpDir, toolboxVersion),
	})

	execCommandsGroup("INSTALANDO eza", []string{
		fmt.Sprintf("wget https://github.com/eza-community/eza/releases/download/v0.21.3/eza_x86_64-unknown-linux-musl.tar.gz -O %s/eza.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s/eza", homeDir, AppImageDir),
		fmt.Sprintf("tar -xf %s/eza.tar.gz -C %s/%s/eza", tmpDir, homeDir, AppImageDir),
		fmt.Sprintf("rm -rf %s/eza.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s", homeDir, BinsDir),
		fmt.Sprintf("ln -s %s/%s/eza/eza %s/%s/eza", homeDir, AppImageDir, homeDir, BinsDir),
	})

	execCommandsGroup("INSTALANDO fzf", []string{
		fmt.Sprintf("wget https://github.com/junegunn/fzf/releases/download/v0.62.0/fzf-0.62.0-linux_amd64.tar.gz -O %s/fzf.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s/fzf", homeDir, AppImageDir),
		fmt.Sprintf("tar -xf %s/fzf.tar.gz -C %s/%s/fzf", tmpDir, homeDir, AppImageDir),
		fmt.Sprintf("rm -rf %s/fzf.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s", homeDir, BinsDir),
		fmt.Sprintf("ln -s %s/%s/fzf/fzf %s/%s/fzf", homeDir, AppImageDir, homeDir, BinsDir),
	})

	execCommandsGroup("INSTALANDO bat", []string{
		fmt.Sprintf("wget https://github.com/sharkdp/bat/releases/download/v0.25.0/bat-v0.25.0-x86_64-unknown-linux-musl.tar.gz -O %s/bat.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s/bat", homeDir, AppImageDir),
		fmt.Sprintf("tar -xf %s/bat.tar.gz -C %s/%s/bat --strip-components 1", tmpDir, homeDir, AppImageDir),
		fmt.Sprintf("rm -rf %s/bat.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s", homeDir, BinsDir),
		fmt.Sprintf("ln -s %s/%s/bat/bat %s/%s/bat", homeDir, AppImageDir, homeDir, BinsDir),
	})

	execCommandsGroup("INSTALANDO zoxide", []string{
		fmt.Sprintf("wget https://github.com/ajeetdsouza/zoxide/releases/download/v0.9.7/zoxide-0.9.7-x86_64-unknown-linux-musl.tar.gz -O %s/zoxide.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s/zoxide", homeDir, AppImageDir),
		fmt.Sprintf("tar -xf %s/zoxide.tar.gz -C %s/%s/zoxide", tmpDir, homeDir, AppImageDir),
		fmt.Sprintf("rm -rf %s/zoxide.tar.gz", tmpDir),
		fmt.Sprintf("mkdir -p %s/%s", homeDir, BinsDir),
		fmt.Sprintf("ln -s %s/%s/zoxide/zoxide %s/%s/zoxide", homeDir, AppImageDir, homeDir, BinsDir),
	})

	execCommandsGroup("Instalando tema fish: Starship", []string{
		fmt.Sprintf("wget https://starship.rs/install.sh -O %s/install.sh", tmpDir),
		fmt.Sprintf("chmod +x %s/install.sh", tmpDir),
		fmt.Sprintf("%s/install.sh", tmpDir),
		fmt.Sprintf("rm %s/install.sh", tmpDir),
	})

	printGroupName("CONFIGURANDO GIT")
	gitConfigPath := fmt.Sprintf("%s/.gitconfig", homeDir)
	err := os.RemoveAll(gitConfigPath)
	cobra.CheckErr(err)
	err = os.WriteFile(gitConfigPath, gitConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO SSH")
	sshConfigPath := fmt.Sprintf("%s/.ssh/config", homeDir)
	err = os.RemoveAll(sshConfigPath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(sshConfigPath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(sshConfigPath, sshConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO 1Password")
	onePasswordConfigPath := fmt.Sprintf("%s/.config/1Password/ssh/agent.toml", homeDir)
	err = os.RemoveAll(onePasswordConfigPath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(onePasswordConfigPath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(onePasswordConfigPath, onePasswordConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO Fish")
	fishConfigPath := fmt.Sprintf("%s/.config/fish/config.fish", homeDir)
	err = os.RemoveAll(fishConfigPath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(fishConfigPath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(fishConfigPath, fishConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO Tema eza")
	ezaThemePath := fmt.Sprintf("%s/.config/eza/theme.yml", homeDir)
	err = os.RemoveAll(ezaThemePath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(ezaThemePath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(ezaThemePath, ezaThemeData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO Tema fastfetch")
	fastfetchConfigPath := fmt.Sprintf("%s/.config/fastfetch/config.jsonc", homeDir)
	err = os.RemoveAll(fastfetchConfigPath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(fastfetchConfigPath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(fastfetchConfigPath, fastfetchConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO Tema starship")
	starshipConfigPath := fmt.Sprintf("%s/.config/starship.toml", homeDir)
	err = os.RemoveAll(starshipConfigPath)
	cobra.CheckErr(err)
	err = os.MkdirAll(filepath.Dir(starshipConfigPath), 0744)
	cobra.CheckErr(err)
	err = os.WriteFile(starshipConfigPath, starshipConfigData, 0744)
	cobra.CheckErr(err)

	printGroupName("CONFIGURANDO GNOME")
	printGroupCommand("Configurando Tema Escuro")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/desktop/interface/color-scheme \"'prefer-dark'\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Habilitando workspaces em todos os monitores")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/mutter/workspaces-only-on-primary \"false\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Habilitando timezone automático")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/desktop/datetime/automatic-timezone \"true\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Configurando formato de horas para 24h")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/desktop/interface/clock-format \"'24h'\"", terminalOptions)
	cobra.CheckErr(err)
	err = terminal.RunCommandRealtime("dconf write /org/gtk/settings/file-chooser/clock-format \"'24h'\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Habilitando updates automáticos da gnome-software")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/software/download-updates \"true\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Desabilitando restaurar sessão no terminal")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/Ptyxis/restore-session \"false\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Configurando layouts de teclado")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/desktop/input-sources/sources \"[('xkb', 'br'), ('xkb', 'us+intl')]\"", terminalOptions)
	cobra.CheckErr(err)

	printGroupCommand("Configurando velocidade do touchpad")
	err = terminal.RunCommandRealtime("dconf write /org/gnome/desktop/peripherals/touchpad/speed \"0.20171673819742497\"", terminalOptions)
	cobra.CheckErr(err)

	for _, font := range NerdFonts {
		execCommandsGroup(fmt.Sprintf("Instalando NerdFont : %s", font), []string{
			fmt.Sprintf("wget https://github.com/ryanoasis/nerd-fonts/releases/download/v3.4.0/%s.zip -O %s/%s.zip", font, tmpDir, font),
			fmt.Sprintf("unzip \"%s/%s.zip\" -d %s/%s", tmpDir, font, tmpDir, font),
			fmt.Sprintf("mkdir -p %s/.local/share/fonts", homeDir),
			fmt.Sprintf("mv %s/%s/*.ttf %s/.local/share/fonts", tmpDir, font, homeDir),
			fmt.Sprintf("rm -rf %s/%s*", tmpDir, font),
		})
	}

	printGroupCommand("Atualizando cache das fontes")
	err = terminal.RunCommandRealtime("fc-cache", terminalOptions)
	cobra.CheckErr(err)

	execCommandsGroup("Setar fish como shell padrão", []string{
		fmt.Sprintf("chsh -s /bin/fish"),
	})
}
