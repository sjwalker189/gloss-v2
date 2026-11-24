package main

import (
	"fmt"
	"time"
)

func main() {
	i := 2
	fmt.Print("Write ", i, " as ")
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}

	switch time.Saturday {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}

	hour := 14
	switch {
	case hour < 12:
		fmt.Println("It's before noon")
	default:
		fmt.Println("It's after noon")
	}

	whatAmI := func(i any) {
		switch i := i.(type) {
		case bool:
			fmt.Println("I'm a bool, negated", !i)
		case int:
			fmt.Println("I'm an int, doubled", i*2)
		default:
			fmt.Printf("Don't know type %T\n", i)
		}
	}
	whatAmI(true)
	whatAmI(1)
	whatAmI("hey")
}
