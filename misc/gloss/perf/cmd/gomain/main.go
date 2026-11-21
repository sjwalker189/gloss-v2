package main

import (
	"fmt"
	"strings"

	"perf/gobench"
)

func main() {
	users := gobench.MakeUsers(100)
	var sb strings.Builder
	gobench.Encode(&sb, gobench.MakeDoc(10))
	f, err := gobench.ParseAll([]string{"a:1:2.5"})
	fmt.Println(f, err, gobench.TotalArea(gobench.MakeShapes(10)), gobench.BuildExpr(5).Eval(map[string]int{"x": 1}),
		gobench.AdultNameLen(users), len(gobench.AdultNames(users)), sb.Len(), gobench.ContextWork(10),
		gobench.Greeting("a", 1, 2), gobench.DivmodSum(10), gobench.LookupSum(map[string]int{"a": 1}, []string{"a"}))
}
