package main

import (
	"bufio"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	serverAddr := flag.String("server", "localhost:8000", "server address in format ip:port")
	flag.Parse()

	conn, err := makeConn(*serverAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	fmt.Printf("Connected to %s\n", *serverAddr)

	done := make(chan struct{})

	go readMessages(conn, done)

	go sendMessage(conn, done)

	<-done
	fmt.Println("Disconnected from server.")
}

func makeConn(serverAddr string) (*tls.Conn, error) {
	conf := &tls.Config{
		InsecureSkipVerify: true,
	}
	return tls.Dial("tcp", serverAddr, conf)
}

func readMessages(conn *tls.Conn, done chan<- struct{}) {
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		log.Println("Error reading from server:", err)
	}
	close(done)
}

func sendMessage(conn *tls.Conn, done chan<- struct{}) {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		text := scanner.Text()

		if text == "/exit" {
			fmt.Println("Exiting cgat...")
			conn.Close()
			close(done)
			return
		}

		_, err := fmt.Fprintln(conn, text)
		if err != nil {
			log.Println("Error sending to server:", err)
			break
		}
	}
}
