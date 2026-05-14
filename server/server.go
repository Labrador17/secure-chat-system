package main

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Client struct {
	conn net.Conn
	name string
}

var clients = make(map[net.Conn]Client)
var clientsMutex sync.Mutex
var messages = make(chan string)

var users = map[string]string{
	"Joshua": "1234",
	"Amos":   "1234",
	"Mark":   "1234",
	"Master": "1234",
}

func logMessage(message string) {
	file, err := os.OpenFile("logs/chat.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Log error:", err)
		return
	}
	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	file.WriteString("[" + timestamp + "] " + message + "\n")
}

func broadcastMessages() {
	for {
		msg := <-messages
		logMessage(msg)

		clientsMutex.Lock()
		for conn := range clients {
			_, err := conn.Write([]byte(msg + "\n"))
			if err != nil {
				conn.Close()
				delete(clients, conn)
			}
		}
		clientsMutex.Unlock()
	}
}

func isAdmin(username string) bool {
	return username == "Master"
}

func kickUser(adminName string, targetName string, adminConn net.Conn) {
	if !isAdmin(adminName) {
		adminConn.Write([]byte("Access denied. Admin only command.\n"))
		return
	}

	clientsMutex.Lock()
	for conn, client := range clients {
		if client.name == targetName {
			conn.Write([]byte("You have been kicked by admin.\n"))
			conn.Close()
			delete(clients, conn)
			clientsMutex.Unlock()

			messages <- targetName + " was kicked by admin " + adminName + "."
			logMessage(adminName + " kicked user: " + targetName)
			return
		}
	}
	clientsMutex.Unlock()

	adminConn.Write([]byte("User not found.\n"))
}

func adminBroadcast(adminName string, announcement string, adminConn net.Conn) {
	if !isAdmin(adminName) {
		adminConn.Write([]byte("Access denied. Admin only command.\n"))
		return
	}

	messages <- "[ADMIN BROADCAST from " + adminName + "]: " + announcement
}

func sendPrivateMessage(sender string, target string, message string) {
	logMessage(fmt.Sprintf("[PRIVATE] %s to %s: %s", sender, target, message))

	clientsMutex.Lock()
	for conn, client := range clients {
		if client.name == target {
			conn.Write([]byte(fmt.Sprintf("[PRIVATE] %s: %s\n", sender, message)))
			clientsMutex.Unlock()
			return
		}
	}

	for conn, client := range clients {
		if client.name == sender {
			conn.Write([]byte("User not found.\n"))
		}
	}
	clientsMutex.Unlock()
}

func receiveFile(reader *bufio.Reader, conn net.Conn, sender string, fileName string, fileSize int64) {
	safeName := filepath.Base(fileName)
	savePath := filepath.Join("received_files", safeName)

	file, err := os.Create(savePath)
	if err != nil {
		conn.Write([]byte("File upload failed: could not create file.\n"))
		return
	}
	defer file.Close()

	_, err = io.CopyN(file, reader, fileSize)
	if err != nil {
		conn.Write([]byte("File upload failed while receiving data.\n"))
		return
	}

	conn.Write([]byte("File uploaded successfully: " + safeName + "\n"))
	messages <- sender + " uploaded file: " + safeName
	logMessage(sender + " uploaded file: " + safeName)
}

func authenticate(conn net.Conn, reader *bufio.Reader) (string, bool) {
	conn.Write([]byte("Enter username: "))
	username, err := reader.ReadString('\n')
	if err != nil {
		return "", false
	}
	username = strings.TrimSpace(username)

	conn.Write([]byte("Enter password: "))
	password, err := reader.ReadString('\n')
	if err != nil {
		return "", false
	}
	password = strings.TrimSpace(password)

	if savedPassword, exists := users[username]; exists && savedPassword == password {
		conn.Write([]byte("Login successful.\n"))
		logMessage(username + " logged in successfully.")
		return username, true
	}

	conn.Write([]byte("Login failed. Connection closing.\n"))
	logMessage("Failed login attempt for username: " + username)
	return "", false
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	name, ok := authenticate(conn, reader)
	if !ok {
		return
	}

	clientsMutex.Lock()
	clients[conn] = Client{conn: conn, name: name}
	clientsMutex.Unlock()

	messages <- name + " joined the chat."

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			clientsMutex.Lock()
			delete(clients, conn)
			clientsMutex.Unlock()

			messages <- name + " left the chat."
			return
		}

		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}

		if message == "/users" {
			var onlineUsers []string

			clientsMutex.Lock()
			for _, client := range clients {
				onlineUsers = append(onlineUsers, client.name)
			}
			clientsMutex.Unlock()

			conn.Write([]byte("Online users: " + strings.Join(onlineUsers, ", ") + "\n"))
			continue
		}

		if strings.HasPrefix(message, "/kick ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				conn.Write([]byte("Usage: /kick username\n"))
				continue
			}

			kickUser(name, parts[1], conn)
			continue
		}

		if strings.HasPrefix(message, "/broadcast ") {
			parts := strings.SplitN(message, " ", 2)
			if len(parts) < 2 {
				conn.Write([]byte("Usage: /broadcast message\n"))
				continue
			}

			adminBroadcast(name, parts[1], conn)
			continue
		}

		if strings.HasPrefix(message, "/sendfile ") {
			parts := strings.SplitN(message, " ", 3)
			if len(parts) < 3 {
				conn.Write([]byte("Usage: /sendfile filename filesize\n"))
				continue
			}

			fileName := parts[1]
			fileSize, err := strconv.ParseInt(parts[2], 10, 64)
			if err != nil || fileSize <= 0 {
				conn.Write([]byte("Invalid file size.\n"))
				continue
			}

			receiveFile(reader, conn, name, fileName, fileSize)
			continue
		}

		if strings.HasPrefix(message, "/private ") {
			parts := strings.SplitN(message, " ", 3)
			if len(parts) < 3 {
				conn.Write([]byte("Usage: /private username message\n"))
				continue
			}

			sendPrivateMessage(name, parts[1], parts[2])
			continue
		}

		messages <- name + ": " + message
	}
}

func main() {
	os.MkdirAll("logs", os.ModePerm)
	os.MkdirAll("received_files", os.ModePerm)

	cert, err := tls.LoadX509KeyPair("certs/cert.pem", "certs/key.pem")
	if err != nil {
		fmt.Println("Certificate error:", err)
		return
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
	}

	listener, err := tls.Listen("tcp", ":9090", config)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("TLS secure chat server with authentication, logging, file transfer, admin commands, and mutex protection running on port 9090...")

	go broadcastMessages()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}

		go handleClient(conn)
	}
}
