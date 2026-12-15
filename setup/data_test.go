package main

import (
	"os"
	"path/filepath"
	"testing"
)

func put(t *testing.T, root, name string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(name), 0644); err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T, root string) {
	for _, n := range []string{"DATA.TWT", "data/DATA.TWT", "data/keymap_0.txt", "data/keymap_1.txt", "data/keymap_2.txt", "data/keymap_3.txt", "data/CARS/one.twt", "data/RACES/road.twt", "data/INTRFACE/options.txt", "data/SOUND/a.wav", "data/32X20X8/a.fnt", "data/64x48x8/b.pix", "data/SAVEDGAMES.ARS", "data/OPTIONS.TXT", "data/SAVEGAME/any.txt", "data/Joystick.txt", "data/debug.log", "data/exe.dll", "carma2.exe", "unins000.exe"} {
		put(t, root, n)
	}
}

func TestImportAndExistingSave(t *testing.T) {
	base := t.TempDir()
	in := filepath.Join(base, "GOG", "My copy", "Гра 2")
	fixture(t, in)
	put(t, in, "music/track02.OGG")
	put(t, in, "music/personal.ogg")
	files, err := scan(filepath.Join(base, "GOG"))
	if err != nil || len(files) != 13 {
		t.Fatalf("%d %v", len(files), err)
	}
	output := filepath.Join(base, "gamedata")
	if err = importData(files, output, func(int, string) {}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"DATA.TWT", "DATA/DATA.TWT", "DATA/INTRFACE/options.txt", "MUSIC/Track02.ogg"} {
		if _, err = os.Stat(filepath.Join(output, n)); err != nil {
			t.Fatal(err)
		}
	}
	put(t, output, "DATA/SAVEDGAMES.ARS")
	if err = importData(files, output, func(int, string) {}); err == nil {
		t.Fatal("overwrote working data")
	}
	saved, _ := os.ReadFile(filepath.Join(output, "DATA/SAVEDGAMES.ARS"))
	if string(saved) != "DATA/SAVEDGAMES.ARS" {
		t.Fatal("save changed")
	}
	if _, err = os.Stat(filepath.Join(in, "data/OPTIONS.TXT")); err != nil {
		t.Fatal("source changed")
	}
}
func TestNoMusicOrIconRequired(t *testing.T) {
	in := t.TempDir()
	fixture(t, in)
	if err := os.Remove(filepath.Join(in, "carma2.exe")); err != nil {
		t.Fatal(err)
	}
	files, err := scan(in)
	if err != nil || len(files) != 12 {
		t.Fatalf("%d %v", len(files), err)
	}
}
func TestIncompleteOrAmbiguous(t *testing.T) {
	base := t.TempDir()
	for _, dir := range []string{"first", "second"} {
		fixture(t, filepath.Join(base, dir))
	}
	if _, err := scan(base); err == nil {
		t.Fatal("ambiguous selection")
	}
	in := filepath.Join(base, "first")
	if err := os.Remove(filepath.Join(in, "data/DATA.TWT")); err != nil {
		t.Fatal(err)
	}
	if _, err := scan(in); err == nil {
		t.Fatal("missing inner archive")
	}
	if _, err := scan(t.TempDir()); err == nil {
		t.Fatal("empty input")
	}
}
func TestLinksCollisionAndChangedSource(t *testing.T) {
	in := t.TempDir()
	fixture(t, in)
	if err := os.Symlink(filepath.Join(in, "DATA.TWT"), filepath.Join(in, "data", "alias.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := scan(in); err == nil {
		t.Fatal("link accepted")
	}
	in = t.TempDir()
	fixture(t, in)
	put(t, in, "data/keyMAP_0.txt")
	if _, err := scan(in); err == nil {
		t.Fatal("collision accepted")
	}
	in = t.TempDir()
	fixture(t, in)
	files, err := scan(in)
	if err != nil {
		t.Fatal(err)
	}
	files[2].size++
	base := t.TempDir()
	if err := importData(files, filepath.Join(base, "gamedata"), func(int, string) {}); err == nil {
		t.Fatal("changed source accepted")
	}
	if dirs, _ := os.ReadDir(base); len(dirs) != 0 {
		t.Fatal("partial installation")
	}
}
func TestBadIcon(t *testing.T) {
	in := t.TempDir()
	fixture(t, in)
	if readIcon(filepath.Join(in, "carma2.exe")) != nil {
		t.Fatal("invalid icon")
	}
}
