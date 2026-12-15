//go:build !handheld

package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed payload.zip
var payload []byte

const title = "Carmageddon II  /  R36S card setup"
const hint = "Select the installed GOG game folder. Its files stay on this computer."

func unpack(dest string) error {
	z, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		if !fs.ValidPath(f.Name) || !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "\\:") || !f.Mode().IsRegular() {
			return errors.New("Invalid port package")
		}
		p := filepath.Join(dest, filepath.FromSlash(f.Name))
		if err = os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			return err
		}
		if err = extract(f, p); err != nil {
			return err
		}
	}
	return nil
}
func extract(f *zip.File, p string) error {
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closed := out.Close()
	if err != nil {
		return err
	}
	return closed
}

// A failed or repeated run must not leave a half-built READY folder or
// merge with output that may now contain a player's own save game.
func prepare(input, base string, show progress) (string, error) {
	files, err := scan(input)
	if err != nil {
		return "", err
	}
	name := "READY"
	for i := 2; ; i++ {
		_, err := os.Lstat(filepath.Join(base, name))
		if os.IsNotExist(err) {
			break
		}
		if err != nil {
			return "", err
		}
		name = fmt.Sprintf("READY %d", i)
	}
	stage, err := os.MkdirTemp(base, ".c2-card-")
	if err != nil {
		return "", fmt.Errorf("Unpack the setup into a writable folder with at least 400 MB free. %w", err)
	}
	defer os.RemoveAll(stage)
	dest := filepath.Join(stage, "ports")
	if err = unpack(dest); err != nil {
		return "", err
	}
	if err = importData(files, filepath.Join(dest, "c2r36s", "gamedata"), show); err != nil {
		return "", err
	}
	target := filepath.Join(base, name)
	if err = os.Rename(stage, target); err != nil {
		return "", err
	}
	return filepath.Join(target, "ports"), nil
}

func main() {
	runtime.LockOSThread()
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	base := filepath.Dir(exe)
	if len(os.Args) == 4 && os.Args[1] == "--batch" {
		path, err := prepare(os.Args[2], os.Args[3], func(int, string) {})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(path)
		return
	}
	if !guiInit() {
		fmt.Fprintln(os.Stderr, "Open this setup in a desktop session.")
		os.Exit(1)
	}
	input := filepath.Join(base, "GOG")
	if len(os.Args) > 1 {
		input = os.Args[1]
	} else if _, e := locate(input); e != nil {
		if _, e = pick(base, "DATA.TWT", true); e == nil {
			input = base
		} else {
			input = choose()
		}
	}
	for input != "" {
		begin()
		path, e := prepare(input, base, update)
		finish()
		if e == nil {
			success(path)
			return
		}
		if !retry(e.Error()) {
			return
		}
		input = choose()
	}
}
