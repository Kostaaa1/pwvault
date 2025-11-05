package tree

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const colorNone = "\033[0m"

func GetLSColor() string {
	lsColors := os.Getenv("LS_COLORS")
	if lsColors == "" {
		return "\033[0;31m"
	}

	colorKey := "di="
	keyId := strings.Index(lsColors, colorKey)

	if keyId != -1 {
		l := keyId + len(colorKey)
		value := lsColors[l : l+5]
		return fmt.Sprintf("\033[%sm", value)
	}

	return "\033[0;31m"
}

type Tree struct {
	ShowSize        bool
	ShowConfigFiles bool
	ShowFileExt     bool
}

func (t Tree) Print(path, title string) {
	fmt.Println(title)
	t.print(path, "")
}

func (t Tree) print(path, prefix string) error {
	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for i, entry := range entries {
		isLastEntry := i == len(entries)-1
		isDir := entry.IsDir()

		name := entry.Name()
		if !t.ShowFileExt {
			name = strings.TrimSuffix(name, filepath.Ext(name))
		}

		if strings.HasPrefix(name, ".") {
			continue
		}

		color := colorNone
		if isDir {
			color = GetLSColor()
		}

		connector := "├──"
		if isLastEntry {
			connector = "└──"
		}

		fmt.Println(prefix + connector + " " + color + name + colorNone)

		if isDir {
			newPrefix := prefix
			if isLastEntry {
				newPrefix += "    "
			} else {
				newPrefix += "│   "
			}

			t.print(filepath.Join(path, name), newPrefix)
		}
	}

	return nil
}
