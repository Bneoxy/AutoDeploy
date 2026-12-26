package app

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func must(ok bool, msg string) {
	if !ok {
		panic(msg)
	}
}
func read(p string) string {
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return ""
	}
	check(e)
	return strings.TrimSpace(string(b))
}
func save(p, s string) {
	f, e := os.CreateTemp(filepath.Dir(p), ".write-*")
	check(e)
	defer os.Remove(f.Name())
	_, e = f.WriteString(s + "\n")
	check(e)
	check(f.Sync())
	check(f.Close())
	check(os.Rename(f.Name(), p))
}
func attempt(fn func()) (failure any) { defer func() { failure = recover() }(); fn(); return nil }
func run(dir string, env []string, show bool, args ...string) string {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = dir
	c.Env = append(os.Environ(), env...)
	tail := new(commandTail)
	c.Stderr = io.MultiWriter(os.Stderr, tail)
	if show {
		c.Stdout = io.MultiWriter(os.Stdout, tail)
		tail.result(c.Run())
		return ""
	}
	b, e := c.Output()
	tail.result(e)
	return strings.TrimSpace(string(b))
}
func lock(p string) *os.File {
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0600)
	check(e)
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		panic("busy, retry later")
	}
	return f
}
func (p Project) file(k string) string { return filepath.Join(p.Dir, k) }
func (p Project) event(s string) {
	line := time.Now().UTC().Format(time.RFC3339) + " " + s
	fmt.Println(p.Name, line)
	f, e := os.OpenFile(p.file("history"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	check(e)
	defer f.Close()
	_, e = fmt.Fprintln(f, line)
	check(e)
}
func exists(path string) bool {
	_, e := os.Lstat(path)
	if os.IsNotExist(e) {
		return false
	}
	check(e)
	return true
}
