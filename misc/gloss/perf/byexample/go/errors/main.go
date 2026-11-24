package main

import (
	"errors"
	"fmt"
)

var ErrTea = errors.New("no more tea available")

func makeTea(arg int) error {
	if arg == 2 {
		return ErrTea
	} else if arg == 4 {
		return fmt.Errorf("making tea: %w", ErrTea)
	}
	return nil
}

func f(arg int) (int, error) {
	if arg == 42 {
		return -1, errors.New("can't work with 42")
	}
	return arg + 3, nil
}

func result(v int, err error) string {
	if err != nil {
		return fmt.Sprintf("Err(%v)", err)
	}
	return fmt.Sprintf("Ok(%d)", v)
}

func main() {
	for _, i := range []int{7, 42} {
		if r, e := f(i); e != nil {
			fmt.Println("f failed:", e)
		} else {
			fmt.Println("f worked:", r)
		}
	}

	for i := range 5 {
		if err := makeTea(i); err != nil {
			if errors.Is(err, ErrTea) {
				fmt.Println("We should buy new tea!")
			}
			continue
		}
		fmt.Println("Tea is ready!")
	}

	fmt.Println(result(f(1)), result(f(42)))
}
