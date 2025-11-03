package tree

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Tree struct {
	Title string
	Root  string
}

// func New(title, root string) *Tree {
// 	return &Tree{title, root}
// }

const colorNone = "\033[0m"

func GetLSColor() string {
	lsColors := os.Getenv("LS_COLORS")
	if lsColors == "" {
		return "\033[0;31m"
	}

	parts := strings.Split(lsColors, ":")
	for _, p := range parts {
		if strings.HasPrefix(p, "di=") {
			code := strings.TrimPrefix(p, "di=")
			return fmt.Sprintf("\033[%sm", code)
		}
	}

	return "\033[0;31m"
}

func (t *Tree) Print() {
	dirColor := GetLSColor()

	// vertical := "│"
	// crossroad := "├──"
	horizontal := "└──"
	connectorWidth := 4

	fmt.Println(t.Title)

	filepath.Walk(t.Root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}

		name := info.Name()
		if strings.HasPrefix(name, ".") {
			if path != t.Root && info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		trimRoot := strings.TrimPrefix(path, t.Root)
		depthParts := strings.Split(trimRoot, string(os.PathSeparator))
		depth := len(depthParts) - 2

		// get color
		color := colorNone
		if info.IsDir() {
			color = dirColor
		}

		// build prefix
		prefix := strings.Repeat(" ", depth*connectorWidth)

		connector := horizontal

		fmt.Printf("%d%s%s%s %s%s\n", depth, prefix, connector, color, info.Name(), colorNone)

		return nil
	})
}
