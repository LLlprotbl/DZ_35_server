package main

import (
	"bufio"
	"log"
	"net"
	"strings"
	"time"
)

const addr = "0.0.0.0:12345"

// Протокол сетевой службы.
const proto = "tcp4"

func main() {
	ln, err := net.Listen(proto, addr)
	if err != nil {
		log.Fatal(err)
	}
	// defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			// обработать ошибку
			log.Fatal(err)
		}
		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {
	tiker := time.Tick(3 * time.Second)
	text1 := []string{
		"Don't communicate by sharing memory, share memory by communicating.",
		"Concurrency is not parallelism.",
		"Channels orchestrate; mutexes serialize.",
		"The bigger the interface, the weaker the abstraction.",
		"Make the zero value useful.",
		"interface{} says nothing.",
	}
	for _, t := range text1 {
		// defer conn.Close()
		reader := bufio.NewReader(conn)
		b, err := reader.ReadBytes('\n')
		if err != nil {
			log.Println(err)
			return
		}
		// Удаление символов конца строки.
		msg := strings.TrimSuffix(string(b), "\n")
		msg = strings.TrimSuffix(msg, "\r")
		// Если получили "time" - пишем время в соединение.
		for {

			conn.Write([]byte(t + "\n"))
			<-tiker
		}

	}

}
