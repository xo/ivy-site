# D7. The examples are programs that a test runs

Status: Proposed.

Every program that a guide shows is a folder of `examples/`: `main.go`,
`args.txt` with the arguments of `go run .`, and `expected.txt` with its
output. `::program` shows the three, and the images that the program drew.
A page never holds a copy of the code.

`examples/examples_test.go` builds and runs each example in its folder, with
the ivy of `go.mod`, and compares its output with `expected.txt`. So a guide
always works with the version of ivy that the site names. With `-update`,
the test writes `expected.txt` again, and copies up to four of the images
that the program drew into `public/examples/<name>/`.

The examples read the sample files of `examples/testdata/`, which
`examples/testdata/NOTICE` lists with their sources and their licenses.
They give ivy only `fonts.FS()`, so their output is the same on every
computer.
