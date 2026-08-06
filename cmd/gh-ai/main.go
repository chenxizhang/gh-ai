package main

import (
	"os"

	"github.com/chenxizhang/gh-ai/internal/agentic"
)

func main() {
	os.Exit(agentic.Run(os.Args[1:], os.Stdout, os.Stderr))
}
