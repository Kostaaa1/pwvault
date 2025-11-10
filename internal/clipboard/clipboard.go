package clipboard

import (
	"fmt"
	"os/exec"
	"runtime"
	"time"
)

var (
	Expire = time.Second * 10
)

func Copy(msg string) error {
	var err error

	switch runtime.GOOS {
	case "darwin":
		err = pbcopy(msg)
	case "linux":
		err = xcopy(msg)
	case "windows":
	}

	return err
}

func xcopy(msg string) error {
	copyCmd := fmt.Sprintf(`echo "%s" | xcopy -selection clipboard`, msg)
	err := exec.Command("bash", "-c", copyCmd).Run()

	expireCmd := fmt.Sprintf(`(sleep %s && echo " " | xcopy -selection clipboard)&`, Expire.String())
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
