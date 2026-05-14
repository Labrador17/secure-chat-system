# Secure Chat App Project Guide

## What is this project?

This is a chat application that runs in the computer's terminal. It works like a basic version of Discord or WhatsApp. Multiple users can connect to a central server, log in with a password, and send messages to each other securely.

## Key Features

* **Encrypted Messages:** It uses TLS (Transport Layer Security) to encrypt messages so no one can intercept them.
* **Multi-User Chat:** Multiple people can connect and chat at the same time.
* **Private Messages:** You can send a direct message to a specific user.
* **File Transfer:** You can send files to the server.
* **Chat Logs:** All public messages are saved to a file called `chat.log`.
* **Admin Controls:** A special admin account can broadcast alerts to everyone or kick users out of the chat.

## How it works

* It is written in the **Go** programming language.
* It uses **Goroutines** to handle multiple users at the exact same time without crashing.
* It uses a **Client-Server** model. One terminal runs the server, and other terminals connect to it as clients.

## How to Set It Up and Run It

### 1. Prerequisites

Make sure you have these installed on your computer:

* Go
* Git
* OpenSSL
* A code editor (like Visual Studio Code)

### 2. Generate Security Keys

Because the chat is encrypted, the server needs a security certificate.

1. Create a folder named `certs` inside your project.
2. Open your terminal and run this exact command to generate the keys:
`openssl req -x509 -newkey rsa:4096 -keyout certs/key.pem -out certs/cert.pem -days 365 -nodes`

### 3. Start the Server

Open your terminal, navigate to the project folder, and run:
`go run server/server.go`
*(Leave this terminal open. This is your server running.)*

### 4. Start the Client (Join the Chat)

Open a **new** terminal window and run:
`go run client/client.go`
*(You can open several new terminal windows and run this command in each one to simulate multiple users talking to each other.)*

## Default Login Accounts

When you run the client, it will ask for a username and password. Use any of these:

| Username | Password | Role |
| --- | --- | --- |
| Joshua | 1234 | Regular User |
| Amos | 1234 | Regular User |
| Mark | 1234 | Regular User |
| Master | 1234 | Admin |

## Chat Commands

Once logged in, just type your message and press Enter to talk to the whole room.

To use special features, type these commands:

* **See online users:** `/users`
* **Send a private message:** `/private Mark Hello there`
* **Send a file:** `/sendfile test_files/test.txt`

**Admin Commands (You must log in as "Master"):**

* **Broadcast an alert:** `/broadcast The server will restart soon`
* **Kick a user:** `/kick Mark`