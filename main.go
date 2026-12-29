package main

import "os"

func main() {
	cli := app{in: os.Stdin, out: os.Stdout, errOut: os.Stderr}
	os.Exit(cli.run(os.Args[1:]))
}
