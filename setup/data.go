// Package main prepares a clean data tree from an installed GOG copy.
// The same scanner and copy verifier run on the PC and the handheld.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const missing = "Choose the installed Carmageddon II folder containing DATA and DATA.TWT. Run the GOG installer on a PC first if you only have setup files."

var track = regexp.MustCompile("(?i)^track([0-9]{2})[.]ogg$")
var dataTypes = strings.Fields(".tif .twt .txt .wav .pix .bon .dat .skl .tab .mat .act .fnt .smk .ifr")
var ignored = strings.Fields("savegame savegames saves savedgames backup backups logs qttm")
var userFiles = strings.Fields("options.txt diagnost.txt savedgames.ars keymap_x.txt joystick.txt")

type asset struct {
	name, path string
	size       int64
}
type progress func(int, string)

func contains(items []string, key string) bool {
	for _, s := range items {
		if key == s {
			return true
		}
	}
	return false
}

func local(path string) (fs.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !(info.IsDir() || info.Mode().IsRegular()) {
		return nil, fmt.Errorf("Use real files instead of shortcuts or links: %s", path)
	}
	return info, nil
}

// Match the exact root, a pasted game folder or one extra directory level.
// Never search the rest of the disk or accept an ambiguous choice.
func locate(base string) (string, error) {
	if info, err := local(base); err != nil || !info.IsDir() {
		return "", errors.New(missing)
	}
	pending := []string{base}
	for depth := 0; depth <= 2; depth++ {
		var matches, children []string
		for _, root := range pending {
			entries, err := os.ReadDir(root)
			if err != nil {
				if depth == 0 {
					return "", err
				}
				continue
			}
			data, twt := false, false
			for _, e := range entries {
				if strings.EqualFold(e.Name(), "DATA") && e.IsDir() {
					data = true
				}
				if strings.EqualFold(e.Name(), "DATA.TWT") && !e.IsDir() {
					twt = true
				}
				if depth < 2 && e.IsDir() && e.Type()&fs.ModeSymlink == 0 && !strings.HasPrefix(e.Name(), ".") && !strings.HasPrefix(strings.ToUpper(e.Name()), "READY") {
					children = append(children, filepath.Join(root, e.Name()))
				}
			}
			if data && twt {
				matches = append(matches, root)
			}
		}
		if len(matches) == 1 {
			return matches[0], nil
		}
		if len(matches) > 1 {
			return "", errors.New("More than one game found. Choose or copy just one installed game folder.")
		}
		pending = children
	}
	return "", errors.New(missing)
}

func pick(root, name string, required bool) (string, error) {
	items, err := os.ReadDir(root)
	if err != nil {
		return "", err
	}
	found := ""
	for _, e := range items {
		if !strings.EqualFold(e.Name(), name) {
			continue
		}
		if found != "" {
			return "", fmt.Errorf("Duplicate name %s in %s", name, root)
		}
		found = filepath.Join(root, e.Name())
		if _, err = local(found); err != nil {
			return "", err
		}
	}
	if found == "" && required {
		return "", errors.New(missing)
	}
	return found, nil
}

func scan(base string) ([]asset, error) {
	root, err := locate(base)
	if err != nil {
		return nil, err
	}
	data, err := pick(root, "DATA", true)
	if err != nil {
		return nil, err
	}
	twt, err := pick(root, "DATA.TWT", true)
	if err != nil {
		return nil, err
	}
	music, err := pick(root, "MUSIC", false)
	if err != nil {
		return nil, err
	}
	var files []asset
	seen := map[string]bool{}
	include := func(path, name string) error {
		if strings.ContainsAny(name, "\\:\n\r") || !fs.ValidPath(name) || seen[strings.ToLower(name)] {
			return fmt.Errorf("Duplicate or invalid card path: %s", name)
		}
		info, err := local(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("Empty or missing game file: %s", name)
		}
		seen[strings.ToLower(name)] = true
		files = append(files, asset{name, path, info.Size()})
		return nil
	}
	if err = include(twt, "DATA.TWT"); err != nil {
		return nil, err
	}
	err = filepath.WalkDir(data, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == data {
			return nil
		}
		name := strings.ToLower(e.Name())
		if strings.HasPrefix(name, ".") || contains(ignored, name) {
			if e.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if e.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("Linked game file: %s", e.Name())
		}
		if e.IsDir() || !contains(dataTypes, filepath.Ext(name)) {
			return nil
		}
		rel, err := filepath.Rel(data, path)
		if err != nil {
			return err
		}
		if filepath.Dir(rel) == "." && contains(userFiles, name) {
			return nil
		}
		return include(path, "DATA/"+filepath.ToSlash(rel))
	})
	if err != nil {
		return nil, err
	}
	for _, name := range []string{"DATA/DATA.TWT", "DATA/Keymap_0.txt", "DATA/Keymap_1.txt", "DATA/Keymap_2.txt", "DATA/Keymap_3.txt"} {
		if !seen[strings.ToLower(name)] {
			return nil, fmt.Errorf("Missing %s. Copy the complete installed game folder.", name)
		}
	}
	for _, name := range []string{"CARS", "RACES", "INTRFACE", "SOUND", "32X20X8", "64x48x8"} {
		found := false
		for key := range seen {
			if strings.HasPrefix(key, strings.ToLower("DATA/"+name+"/")) {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("Missing DATA/%s files. Copy the complete installed game folder.", name)
		}
	}
	if music != "" {
		entries, err := os.ReadDir(music)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			m := track.FindStringSubmatch(e.Name())
			if len(m) == 0 {
				continue
			}
			if err = include(filepath.Join(music, e.Name()), "MUSIC/Track"+m[1]+".ogg"); err != nil {
				return nil, err
			}
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	return files, nil
}

func copyChecked(file asset, dest string, buf []byte) error {
	in, err := os.Open(file.path)
	if err != nil {
		return err
	}
	defer in.Close()
	path := filepath.Join(dest, filepath.FromSlash(file.name))
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.CopyBuffer(io.MultiWriter(out, h), in, buf)
	closed := out.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	if n != file.size {
		return fmt.Errorf("Source changed while copying %s", file.name)
	}
	check, err := os.Open(path)
	if err != nil {
		return err
	}
	defer check.Close()
	actual := sha256.New()
	if _, err = io.CopyBuffer(actual, check, buf); err != nil {
		return err
	}
	if !bytes.Equal(actual.Sum(nil), h.Sum(nil)) {
		return fmt.Errorf("Read-back failed for %s", file.name)
	}
	return nil
}

func importData(files []asset, dest string, show progress) error {
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return fmt.Errorf("Existing gamedata left untouched. Back it up before making a fresh installation.")
	}
	stage, err := os.MkdirTemp(filepath.Dir(dest), ".c2-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage) // Only the private scratch directory created just above.
	buf := make([]byte, 128*1024)
	percent := -1
	for i, f := range files {
		if pct := i * 100 / len(files); pct != percent {
			show(pct, "Copying and checking game files")
			percent = pct
		}
		if err = copyChecked(f, stage, buf); err != nil {
			return fmt.Errorf("Could not copy %s. Check space and write access. %w", f.name, err)
		}
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		return errors.New("Another copy already exists. Your files are unchanged.")
	}
	if err = os.Rename(stage, dest); err != nil {
		return err
	}
	addIcon(files, filepath.Dir(dest))
	show(100, "Ready")
	return nil
}
