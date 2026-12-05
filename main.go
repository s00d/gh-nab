// gh-nab: install anything straight from git repos, as a gh extension.
package main

import (
	"os"

	"github.com/s00d/gh-nab/internal/cli"
)

func main() { os.Exit(cli.Execute()) }
