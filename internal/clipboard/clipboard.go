package clipboard

import (
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

var (
	Expire = time.Second * 45
)

func Copy(msg string) error {
	var err error

	switch runtime.GOOS {
	case "darwin":
		err = pbcopy(msg)
	case "linux":
		err = xclip(msg)
	case "windows":
	}

	return err
}

func xclip(msg string) error {
	copyCmd := fmt.Sprintf(`echo "%s" | xclip -selection clipboard`, msg)
	err := exec.Command("bash", "-c", copyCmd).Run()

	expireCmd := fmt.Sprintf(`(sleep %s && echo " " | xclip -selection clipboard)&`, Expire.String())
	exec.Command("bash", "-c", expireCmd).Start()

	return err
}

func pbcopy(msg string) error {
	copyCmd := fmt.Sprintf(`echo "%s" | pbcopy`, msg)
	err := exec.Command("bash", "-c", copyCmd).Run()
	expireCmd := fmt.Sprintf(`(sleep %s && echo " " | pbcopy)&`, Expire.String())
	exec.Command("bash", "-c", expireCmd).Start()
	return err
}
