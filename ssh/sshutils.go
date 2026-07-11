package ssh

import (
	"fmt"
	"net"
	"time"

	sshLib "golang.org/x/crypto/ssh"
)

func GetSSHKeyAuth(sshKey string) (sshLib.AuthMethod, error) {
	// Parse the private key
	signer, err := sshLib.ParsePrivateKey([]byte(sshKey))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return sshLib.PublicKeys(signer), nil
}

func GetSSHClient(sshUsername, sshIP, sshPort, sshKey string) (*sshLib.Client, error) {
	sshAuth, err := GetSSHKeyAuth(sshKey)

	if err != nil {
		return nil, fmt.Errorf("error getting ssh key auth: %v", err)
	}

	sshClient, err := sshLib.Dial("tcp", net.JoinHostPort(sshIP, sshPort), &sshLib.ClientConfig{
		User:            sshUsername,
		Auth:            []sshLib.AuthMethod{sshAuth},
		Timeout:         5 * time.Second,
		HostKeyCallback: sshLib.InsecureIgnoreHostKey(),
	})

	if err != nil {
		return nil, fmt.Errorf("error connecting to ssh: %v", err)
	}

	return sshClient, nil
}
