// Command vth is a HashiCorp Vault token helper storing one token per VAULT_ADDR.
package main

import (
	"os"

	"github.com/devops247-online/vth/cmd"
)

func main() {
	os.Exit(cmd.Execute(os.Args[1:], os.Stdout, os.Stderr))
}
