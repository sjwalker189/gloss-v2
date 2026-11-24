package main

import (
	"errors"
	"fmt"
)

type Config struct {
	Host string
	Port int
}

func parsePort(s string) (int, error) {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("bad port %q", s)
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

func lookup(m map[string]string, k string) (string, error) {
	if v, ok := m[k]; ok {
		return v, nil
	}
	return "", errors.New("missing " + k)
}

func load(m map[string]string) (Config, error) {
	host, err := lookup(m, "host")
	if err != nil {
		return Config{}, err
	}
	p, err := lookup(m, "port")
	if err != nil {
		return Config{}, err
	}
	port, err := parsePort(p)
	if err != nil {
		return Config{}, err
	}
	return Config{Host: host, Port: port}, nil
}

func sum(a, b string) (int, error) {
	x, err := parsePort(a)
	if err != nil {
		return 0, err
	}
	y, err := parsePort(b)
	if err != nil {
		return 0, err
	}
	return x + y, nil
}

func initials(first, last *string) (string, bool) {
	if first == nil || last == nil {
		return "", false
	}
	return (*first)[:1] + (*last)[:1], true
}

func result[T any](v T, err error) string {
	if err != nil {
		return fmt.Sprintf("Err(%v)", err)
	}
	return fmt.Sprintf("Ok(%v)", v)
}

func option[T any](v T, ok bool) string {
	if !ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", v)
}

func main() {
	fmt.Println(result(load(map[string]string{"host": "localhost", "port": "8080"})))
	fmt.Println(result(load(map[string]string{"host": "localhost", "port": "80x"})))
	fmt.Println(result(load(map[string]string{})))
	fmt.Println(result(sum("1", "2")), result(sum("1", "two")))
	ada, lovelace := "Ada", "Lovelace"
	fmt.Println(option(initials(&ada, &lovelace)), option(initials(&ada, nil)))
}
