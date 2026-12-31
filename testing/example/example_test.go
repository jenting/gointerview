package example_test

import (
	"fmt"

	"github.com/jenting/gointerview/testing/example"
)

func ExampleToLower() {
	fmt.Println(example.ToLower("HELLO"))
	fmt.Println(example.ToLower("hello"))

	// Output:
	// hello
	// hello
}
