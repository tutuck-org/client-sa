package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
)

func connect(server string) (io.ReadWriteCloser, error) {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".tutuck")
	privPath := filepath.Join(dir, "key")

	key, err := os.ReadFile(privPath)
	if err != nil {
		return nil, fmt.Errorf("Cannot read key: %v", err)
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("Cannot parse key: %v", err)
	}

	config := &ssh.ClientConfig{
		User:            "any",
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}

	client, err := ssh.Dial("tcp", server, config)
	if err != nil {
		return nil, err
	}

	channel, _, err := client.OpenChannel("session", nil)
	if err != nil {
		return nil, err
	}

	return struct {
		io.Reader
		io.Writer
		io.Closer
	}{channel, channel, client}, nil
}

func handle(conn io.ReadWriteCloser) {
	buf := make([]byte, 1024)
	for {
		n, _ := conn.Read(buf)

		fmt.Println(string(buf[:n]))
	}
}

func main() {
	server := os.Args[1]
	conn, err := connect(server)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	handle(conn)
}
