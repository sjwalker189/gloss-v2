package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

type User struct {
	Name string
	Age  int
}

func some(v any, ok bool) string {
	if !ok {
		return "None"
	}
	return fmt.Sprintf("Some(%v)", v)
}

func main() {
	xs := []int{1, 2, 3, 4, 5, 6}

	var tens []int
	for _, x := range xs {
		tens = append(tens, x*10)
	}
	fmt.Println(tens)

	var evens []int
	for _, x := range xs {
		if x%2 == 0 {
			evens = append(evens, x)
		}
	}
	fmt.Println(evens)

	sum := 0
	for _, x := range xs {
		sum += x
	}
	fmt.Println(sum)

	var squares []int
	for _, x := range xs {
		if x > 2 {
			squares = append(squares, x*x)
		}
	}
	fmt.Println(squares)

	rev := make([]int, 0, len(xs))
	for i := len(xs) - 1; i >= 0; i-- {
		rev = append(rev, xs[i])
	}
	fmt.Println(rev)

	anyGt5 := false
	for _, x := range xs {
		if x > 5 {
			anyGt5 = true
			break
		}
	}
	allPos := true
	for _, x := range xs {
		if !(x > 0) {
			allPos = false
			break
		}
	}
	count := 0
	for _, x := range xs {
		if x%3 == 0 {
			count++
		}
	}
	fmt.Println(anyGt5, allPos, count)

	found, foundOK := 0, false
	idx := -1
	for _, x := range xs {
		if x > 3 {
			found, foundOK = x, true
			break
		}
	}
	for i, x := range xs {
		if x > 3 {
			idx = i
			break
		}
	}
	first, firstOK := 0, len(xs) > 0
	last, lastOK := 0, len(xs) > 0
	if len(xs) > 0 {
		first, last = xs[0], xs[len(xs)-1]
	}
	fmt.Println(some(found, foundOK), idx, some(first, firstOK), some(last, lastOK))

	users := []User{{"ada", 36}, {"bob", 17}, {"cy", 52}}
	var names []string
	for _, u := range users {
		if u.Age >= 18 {
			names = append(names, strings.ToUpper(u.Name))
		}
	}
	fmt.Println(names)

	var flat []string
	for _, u := range users {
		flat = append(flat, u.Name, fmt.Sprint(u.Age))
	}
	fmt.Println(flat)
	for i, u := range users {
		fmt.Print(i, ":", u.Name, " ")
	}
	fmt.Println()

	words := []string{"apple", "avocado", "banana", "blueberry", "cherry"}
	groups := map[string][]string{}
	for _, w := range words {
		k := w[:1]
		groups[k] = append(groups[k], w)
	}
	var keys []string
	for k := range groups {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Println(k, groups[k])
	}

	var stack []string
	stack = append(stack, "a", "b", "c")
	top := stack[len(stack)-1]
	stack = stack[:len(stack)-1]
	fmt.Println(some(top, true), stack)
	stack = slices.Insert(stack, 0, "z")
	slices.SortStableFunc(stack, strings.Compare)
	bi := slices.Index(stack, "b")
	fmt.Println(stack, slices.Contains(stack, "z"), some(bi, bi >= 0), some("", 9 < len(stack)))

	nums := []int{5, 3, 8, 1}
	sorted := slices.Clone(nums)
	slices.SortStableFunc(sorted, func(a, b int) int { return a - b })
	fmt.Println(sorted, nums, len(nums) == 0)
	fmt.Println(nums[:2], nums[3:], append(slices.Clone(nums), 9))

	ages := map[string]int{"ada": 36}
	var entries []string
	var values []int
	for k, v := range ages {
		entries = append(entries, fmt.Sprintf("(%v, %v)", k, v))
	}
	for _, v := range ages {
		values = append(values, v)
	}
	age, ok := ages["ada"]
	fmt.Println(entries, values, some(age, ok))

	type IDs = []int
	ids := IDs{3, 1, 2}
	var shifted []int
	for _, i := range ids {
		shifted = append(shifted, i+100)
	}
	fmt.Println(shifted)
}
