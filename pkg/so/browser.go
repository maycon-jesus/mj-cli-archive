package so

import (
	"os/exec"
	"runtime"
)

func OpenBrowserUrl(url string) error {

	var cmd string
	var args []string

	switch runtime.GOOS {
	case "linux":
		cmd = "xdg-open"
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler"}
	case "darwin":
		cmd = "open"
	}

	args = append(args, url)
	if err := exec.Command(cmd, args...).Start(); err != nil {
		return err
	}

	return nil
}
