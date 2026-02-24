package main

import (
	"fmt"
	"log"
	"modules"
	"shell"
)

func main() {
	// Single host
	client, err := shell.NewSSHClient(shell.SSHConfig{
		Host:           "13.232.224.198",
		Port:           "22",
		User:           "ubuntu",
		PrivateKeyPath: "/home/shivam/Documents/keys/Biglocal.pem",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	output := client.Raw("uname -a")
	fmt.Printf("Output: %s\nError: %s\nExit Code: %d\n", output.StdOut, output.StdErr, output.ExitCode)

	if err := modules.DockerInstall(client); err != nil {
		log.Fatal(err)
	}
}
