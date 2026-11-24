package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func double(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n * 2, nil
}

func roundTrip(dir, text string) (string, error) {
	path := filepath.Join(dir, "gloss-interop.txt")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return "", err
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func parseBoth(a, b string) (int, error) {
	x, err := strconv.Atoi(a)
	if err != nil {
		return 0, err
	}
	y, err := strconv.Atoi(b)
	if err != nil {
		return 0, err
	}
	return x + y, nil
}

func result[T any](v T, err error) string {
	if err != nil {
		return fmt.Sprintf("Err(%v)", err)
	}
	return fmt.Sprintf("Ok(%v)", v)
}

func main() {
	_, derr := double("x")
	fmt.Println(result(double("21")), derr != nil)

	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	fmt.Println(result(roundTrip(os.TempDir(), "hi from gloss")))

	sum, err := parseBoth("1", "2")
	fmt.Println(sum, err)
	_, err = parseBoth("1", "two")
	fmt.Println(err)

	before, after, found := strings.Cut("key=value", "=")
	fmt.Println(before, after, found)
	cb, _, cf := strings.Cut("a:b", ":")
	fmt.Println(cb, cf)

	b, err := strconv.ParseBool("maybe")
	if err != nil {
		b = false
	}
	fmt.Println(b)
	f, err := os.Open("/does/not/exist")
	if err == nil {
		f.Close()
	}
	fmt.Println(err != nil)
}
