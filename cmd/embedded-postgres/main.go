// embedded-postgres runs PostgreSQL for tests and supervises its process tree.
package main

import (
	"context"
	"fmt"
	"os"

	ep "github.com/fergusstrange/embedded-postgres/v2"
	"github.com/fergusstrange/embedded-postgres/v2/internal/cli"
)

func main() { os.Exit(run()) }
func run() int {
	prepareSignals()
	ep.SuperviseIfRequested()
	ctx, cancel := cli.NotifyContext(context.Background())
	defer cancel()
	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return (cli.App{In: os.Stdin, Out: os.Stdout, Err: os.Stderr, Getenv: os.Getenv, Executable: executable}).Main(ctx, os.Args[1:])
}
