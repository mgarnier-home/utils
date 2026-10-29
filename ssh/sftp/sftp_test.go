package sftp

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// newTestSSHClient démarre un serveur SSH en mémoire qui sert le sous-système sftp sur le système de
// fichiers local, et renvoie un client connecté : les copies se vérifient sur de vrais fichiers.
func newTestSSHClient(t *testing.T) *ssh.Client {
	t.Helper()

	_, hostKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(hostKey)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(signer)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serveSFTP(conn, config)
		}
	}()

	client, err := ssh.Dial("tcp", listener.Addr().String(), &ssh.ClientConfig{
		User:            "test",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })

	return client
}

func serveSFTP(conn net.Conn, config *ssh.ServerConfig) {
	_, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)

	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			newChannel.Reject(ssh.UnknownChannelType, "")
			continue
		}
		channel, channelRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		go func() {
			defer channel.Close()
			for req := range channelRequests {
				// Charge utile d'une requête subsystem : longueur sur 4 octets puis le nom.
				isSFTP := req.Type == "subsystem" && len(req.Payload) > 4 &&
					string(req.Payload[4:4+binary.BigEndian.Uint32(req.Payload)]) == "sftp"
				req.Reply(isSFTP, nil)
				if isSFTP {
					if server, err := sftp.NewServer(channel); err == nil {
						server.Serve()
						server.Close()
					}
					return
				}
			}
		}()
	}
}

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func checkTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Errorf("%s : %v", name, err)
			continue
		}
		if string(got) != want {
			t.Errorf("%s : contenu différent", name)
		}
	}
}

var testFiles = map[string]string{
	"a.txt":            "contenu a",
	"sub/b.txt":        "contenu b",
	"sub/deep/big.bin": string(make([]byte, 300_000)),
}

func TestLocalToRemoteProgressCopiesDirectory(t *testing.T) {
	client := newTestSSHClient(t)
	local, remote := t.TempDir(), filepath.Join(t.TempDir(), "dest")
	writeTree(t, local, testFiles)

	var lastPercent float64
	err := LocalToRemoteProgress(client, local, remote, func(_ int64, percent float64, _ int64) {
		lastPercent = percent
	})
	if err != nil {
		t.Fatalf("LocalToRemoteProgress: %v", err)
	}

	checkTree(t, remote, testFiles)
	if lastPercent < 99.9 {
		t.Errorf("progression finale %.1f %%, attendu 100 %%", lastPercent)
	}
}

// Cas d'autosaver : un seul fichier envoyé vers un chemin de fichier distant.
func TestLocalToRemoteProgressCopiesSingleFile(t *testing.T) {
	client := newTestSSHClient(t)
	local := filepath.Join(t.TempDir(), "backup.zip.gpg")
	if err := os.WriteFile(local, []byte("chiffré"), 0o644); err != nil {
		t.Fatal(err)
	}
	remote := filepath.Join(t.TempDir(), "backup.zip.gpg")

	if err := LocalToRemoteProgress(client, local, remote, func(int64, float64, int64) {}); err != nil {
		t.Fatalf("LocalToRemoteProgress: %v", err)
	}

	if got, err := os.ReadFile(remote); err != nil || string(got) != "chiffré" {
		t.Errorf("fichier distant %q, %v", got, err)
	}
}

func TestRemoteToLocalProgressCopiesDirectory(t *testing.T) {
	client := newTestSSHClient(t)
	remote, local := t.TempDir(), filepath.Join(t.TempDir(), "dest")
	writeTree(t, remote, testFiles)

	if err := RemoteToLocalProgress(client, remote, local, func(int64, float64, int64) {}); err != nil {
		t.Fatalf("RemoteToLocalProgress: %v", err)
	}

	checkTree(t, local, testFiles)
}

// Sans fonction de progression, la copie doit fonctionner au lieu de paniquer.
func TestCopiesWithoutProgress(t *testing.T) {
	client := newTestSSHClient(t)
	local, remote := t.TempDir(), filepath.Join(t.TempDir(), "dest")
	writeTree(t, local, testFiles)

	if err := LocalToRemote(client, local, remote); err != nil {
		t.Fatalf("LocalToRemote: %v", err)
	}
	checkTree(t, remote, testFiles)

	back := filepath.Join(t.TempDir(), "back")
	if err := RemoteToLocalProgress(client, remote, back, nil); err != nil {
		t.Fatalf("RemoteToLocalProgress: %v", err)
	}
	checkTree(t, back, testFiles)
}

func TestRemoteToLocal(t *testing.T) {
	client := newTestSSHClient(t)
	remote, local := t.TempDir(), filepath.Join(t.TempDir(), "dest")
	writeTree(t, remote, testFiles)

	if err := RemoteToLocal(client, local, remote); err != nil {
		t.Fatalf("RemoteToLocal: %v", err)
	}
	checkTree(t, local, testFiles)
}
