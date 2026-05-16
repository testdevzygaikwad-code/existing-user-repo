package main

import "fmt"

// LessonBasicTypes shows built-in types, zero values, runes, and simple conversions.
func LessonBasicTypes() {
	fmt.Println("--- Lesson: basic types & zero values ---")

	var b bool
	var i int
	var f float64
	var s string
	fmt.Printf("zero values: bool=%v int=%d float=%g string=%q\n", b, i, f, s)

	var small int32 = 42
	wider := int64(small)
	fmt.Println("same number, wider type int32 -> int64:", wider)

	r := 'न'
	fmt.Printf("rune (alias for int32) %q has Unicode code point %d\n", r, r)

	pi := 3.9
	trunc := int(pi)
	fmt.Println("converting float64 to int truncates toward zero:", trunc)
}
