package shell

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
)

var verbose = os.Getenv("VERBOSE") == "true"

type Exec interface {
	Raw(command string) ShellOutput
	Run(command string) (string, error)
	RunP(command string) string
	Utils
}

type ShellOutput struct {
	StdOut   string
	StdErr   string
	ExitCode int
}

type SSHClient struct {
	client *ssh.Client
	config *ssh.ClientConfig
	host   string
	port   string
}

type SSHConfig struct {
	Host           string
	Port           string
	User           string
	PrivateKeyPath string
	Timeout        time.Duration
}

func NewSSHClient(config SSHConfig) (*SSHClient, error) {
	if config.Port == "" {
		config.Port = "22"
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	key, err := loadPrivateKey(config.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	sshConfig := &ssh.ClientConfig{
		User: config.User,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(key),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         config.Timeout,
	}

	address := net.JoinHostPort(config.Host, config.Port)
	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %w", err)
	}

	return &SSHClient{
		client: client,
		config: sshConfig,
		host:   config.Host,
		port:   config.Port,
	}, nil
}

func loadPrivateKey(path string) (ssh.Signer, error) {
	if path == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(homeDir, ".ssh", "id_rsa")
	}

	key, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	return signer, nil
}

func (s *SSHClient) Raw(command string) ShellOutput {
	session, err := s.client.NewSession()
	if err != nil {
		return ShellOutput{ExitCode: 9998}
	}
	defer session.Close()

	var outBuf, errBuf bytes.Buffer
	session.Stdout = &outBuf
	session.Stderr = &errBuf

	err = session.Run(command)

	if verbose {
		fmt.Println(command)
		fmt.Println(outBuf.String() + errBuf.String())
	}

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			exitCode = exitErr.ExitStatus()
		} else {
			exitCode = 9999 // default exit code in case of error with any exit code
		}
	}

	return ShellOutput{outBuf.String(), errBuf.String(), exitCode}
}

func (s *SSHClient) Run(command string) (string, error) {
	output := s.Raw(command)
	if output.ExitCode != 0 {
		errTxt := "unexpected error occured, exit code:" + strconv.Itoa(output.ExitCode) + " command:" + command
		return "", errors.New(errTxt)
	}
	return output.StdOut + output.StdErr, nil
}

func (s *SSHClient) RunP(command string) string {
	stdStream, err := s.Run(command)
	if err == nil {

		return stdStream
	}
	panic(err)
}

func (s *SSHClient) Close() error {
	if s.client != nil {
		return s.client.Close()
	}
	return nil
}
