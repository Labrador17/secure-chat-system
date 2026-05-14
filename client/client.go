package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
)

func receiveMessages(conn net.Conn) {
	serverReader := bufio.NewReader(conn)

	for {
		message, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Println("\nDisconnected from server.")
			os.Exit(0)
		}

		fmt.Print("\r" + strings.TrimSpace(message) + "\n")
		fmt.Print("You: ")
	}
}

func sendFile(conn net.Conn, filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Println("Could not open file:", err)
		return
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		fmt.Println("Could not read file info:", err)
		return
	}

	fileName := filepath.Base(filePath)
	fileSize := fileInfo.Size()

	header := fmt.Sprintf("/sendfile %s %d\n", fileName, fileSize)
	_, err = conn.Write([]byte(header))
	if err != nil {
		fmt.Println("Could not send file header:", err)
		return
	}

	_, err = io.Copy(conn, file)
	if err != nil {
		fmt.Println("Could not send file data:", err)
		return
	}
}

func main() {
	config := &tls.Config{
		InsecureSkipVerify: true,
	}

	conn, err := tls.Dial("tcp", "localhost:9090", config)
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer conn.Close()

	serverReader := bufio.NewReader(conn)
	inputReader := bufio.NewReader(os.Stdin)

	usernamePrompt, _ := serverReader.ReadString(':')
	fmt.Print(usernamePrompt + " ")
	username, _ := inputReader.ReadString('\n')
	conn.Write([]byte(username))

	passwordPrompt, _ := serverReader.ReadString(':')
	fmt.Print(passwordPrompt + " ")
	password, _ := inputReader.ReadString('\n')
	conn.Write([]byte(password))

	loginResult, _ := serverReader.ReadString('\n')
	fmt.Println(strings.TrimSpace(loginResult))

	if strings.Contains(loginResult, "failed") {
		return
	}

	fmt.Println("Connected to TLS secure chat server.")
	fmt.Println("Commands: /users | /private username message | /sendfile path/to/file")

	go receiveMessages(conn)

	for {
		fmt.Print("You: ")

		message, err := inputReader.ReadString('\n')
		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		message = strings.TrimSpace(message)

		if message == "" {
			continue
		}

		if strings.HasPrefix(message, "/sendfile ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				fmt.Println("Usage: /sendfile path/to/file")
				continue
			}

			sendFile(conn, parts[1])
			continue
		}

		_, err = conn.Write([]byte(message + "\n"))
		if err != nil {
			fmt.Println("Error sending message:", err)
			return
		}
	}
}
