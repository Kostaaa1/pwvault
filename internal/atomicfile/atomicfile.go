package atomicfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// add support for file batching so they can be renamed together? if one write fails = all fails

func WriteFile(filename string, data []byte) (err error) {
	if stat, err := os.Stat(filename); err == nil && !stat.Mode().IsRegular() {
		return errors.New("")
	}

	f, err := os.CreateTemp(filepath.Dir(filename), filepath.Base(filename)+".tmp")
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(f.Name())
		}
	}()

	if _, err := f.Write(data); err != nil {
		return err
	}

	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	fmt.Println("test: ", f.Name())
	if err := os.Rename(f.Name(), filename); err != nil {
		return err
	}

	return nil
}
