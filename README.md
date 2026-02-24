# Devops Automation

Project to automate devops stuff of configuring machines with SSH. Similar to Ansible

### Example for working with a single Host

```go
// Single host
client, err := shell.NewSSHClient(shell.SSHConfig{
    Host:           "192.168.1.100",
    Port:           "22",
    User:           "ubuntu",
    PrivateKeyPath: "/home/user/.ssh/id_rsa",
})
if err != nil {
    log.Fatal(err)
}
defer client.Close()

output := client.Run("uname -a")
fmt.Printf("Output: %s\nError: %s\nExit Code: %d\n", output.StdOut, output.StdErr, output.ExitCode)
```

### Example for working with a multiple Host

```go
// Multiple hosts (inventory)
inventory := shell.NewInventory()
defer inventory.Close()

inventory.AddHost("web1", shell.SSHConfig{
    Host:           "192.168.1.100",
    User:           "ubuntu",
    PrivateKeyPath: "/home/user/.ssh/id_rsa",
})

inventory.AddHost("web2", shell.SSHConfig{
    Host:           "192.168.1.101",
    User:           "ubuntu",
    PrivateKeyPath: "/home/user/.ssh/id_rsa",
})

results := inventory.RunOnAll("uptime")
for host, result := range results {
    fmt.Printf("Host: %s\nOutput: %s\n", host, result.StdOut)
}

// Get specific host
host, _ := inventory.GetHost("web1")
output = host.Run("df -h")
fmt.Printf("Output: %s\n", output.StdOut+output.StdErr)
```
