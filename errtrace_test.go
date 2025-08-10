package errtrace

import (
	"errors"
	"fmt"
)

func ExampleWrap_default() {
	fmt.Println(foo())
	// Output: runtime.main: main.main: testing.(*M).Run: testing.runExamples: testing.runExample: github.com/NikitaShlyakhtin/errtrace.ExampleWrap_default: github.com/NikitaShlyakhtin/errtrace.foo: github.com/NikitaShlyakhtin/errtrace.bar: internal error
}

func ExampleWrap_withHideFullPaths() {
	fmt.Println(foo(WithHideFullPaths()))
	// Output: runtime.main: main.main: testing.(*M).Run: testing.runExamples: testing.runExample: errtrace.ExampleWrap_withHideFullPaths: errtrace.foo: errtrace.bar: internal error
}

func ExampleWrap_withHidePackageNames() {
	fmt.Println(foo(WithHidePackageNames()))
	// Output: main: main: Run: runExamples: runExample: ExampleWrap_withHidePackageNames: foo: bar: internal error
}

func ExampleWrap_withDelimiter() {
	fmt.Println(foo(WithDelimiter("\n")))
	// Output: runtime.main
	// main.main
	// testing.(*M).Run
	// testing.runExamples
	// testing.runExample
	// github.com/NikitaShlyakhtin/errtrace.ExampleWrap_withDelimiter
	// github.com/NikitaShlyakhtin/errtrace.foo
	// github.com/NikitaShlyakhtin/errtrace.bar: internal error
}

func foo(opts ...Option) error {
	return bar(opts...)
}

func bar(opts ...Option) error {
	return Wrap(errors.New("internal error"), opts...)
}
