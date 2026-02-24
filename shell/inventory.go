package shell

import (
	"fmt"
)

type Inventory struct {
	hosts map[string]*SSHClient
}

func NewInventory() *Inventory {
	return &Inventory{
		hosts: make(map[string]*SSHClient),
	}
}

func (inv *Inventory) AddHost(name string, config SSHConfig) error {
	client, err := NewSSHClient(config)
	if err != nil {
		return err
	}
	inv.hosts[name] = client
	return nil
}

func (inv *Inventory) GetHost(name string) (Exec, error) {
	client, ok := inv.hosts[name]
	if !ok {
		return nil, fmt.Errorf("host %s not found", name)
	}
	return client, nil
}

func (inv *Inventory) RunOnAll(command string) map[string]ShellOutput {
	results := make(map[string]ShellOutput)

	for name, client := range inv.hosts {
		output := client.Raw(command)
		results[name] = output
	}

	return results
}

func (inv *Inventory) Close() {
	for _, client := range inv.hosts {
		client.Close()
	}
}
