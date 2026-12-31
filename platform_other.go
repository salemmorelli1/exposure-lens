//go:build !windows

package main

import (
	"errors"
	"os"
	"strings"
)

func systemDir() (string, error) { return "", errors.New("requires Windows") }
func localBase() (string, error) { return os.UserCacheDir() }
func ordinary(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0
}
func openLocal(string) bool { return false }

func localInput(path string) bool { return !strings.HasPrefix(path, "//") }
