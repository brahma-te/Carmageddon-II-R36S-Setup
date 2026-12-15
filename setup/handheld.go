//go:build handheld

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// Only the launcher invokes this helper. It never touches an existing profile.
func main() {
	exe, err := os.Executable()
	if err == nil {
		app := filepath.Dir(filepath.Dir(exe))
		root := filepath.Dir(app)
		if _, e := os.Stat(filepath.Join(app, "bin", "carpocalypse2")); e != nil {
			err = fmt.Errorf("Missing port files. Extract the complete c2r36s.zip in ports.")
		} else {
			var files []asset
			files, err = scan(filepath.Join(root, "data"))
			if err == nil {
				err = importData(files, filepath.Join(root, "gamedata"), func(p int, msg string) {
					if p%10 == 0 {
						fmt.Printf("%s %d%%\n", msg, p)
					}
				})
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
