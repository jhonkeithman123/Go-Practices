# This is my repository for golang practices

## Discovered features of go

- **rune** -> a unicode representation, its an int32 all of its value is a unicode value (modern character assignment than ascii)

- **[]rune** -> a slice of rune

- **loops** -> go has only one iterable statements and its only for loop, (no while and no do while)

- **Ternary Operator** -> There are **no** ternary operators in go `condition ? true : false`
- **Importing libraries** -> when importing libraries like fmt, strings, etc, you can call them as is for example:

`import "fmt"`

to use them you must call fmt and the function inside it

`fmt.Println("Hello")`

but you can also do aliasing

`import f "fmt"`

you can use the alias `f` instead of the whole `fmt`

`f.Println("Hello")`

or you can import all functions in the library

`import . "fmt"`

you can call them without fmt if you do this for example:

`Println("Hello")`

this can be helpful when you are building simple programs but discouraged in large projects
