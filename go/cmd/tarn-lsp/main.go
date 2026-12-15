package main

import (
	"fmt"
	"os"

	"github.com/fletcharoo/tarn/go/internal/lsp"
)

func main() {
	if err := lsp.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tarn-lsp:", err)
		os.Exit(1)
	}
}
