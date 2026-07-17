package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

func main() {
	// example1()
	// example2()
	example3()
}

func example1() {
	http.HandleFunc(
		"/hello",
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, "Hello!")
		},
	)
	http.HandleFunc(
		"/headers",
		func(w http.ResponseWriter, r *http.Request) {
			for name, values := range r.Header {
				for _, value := range values {
					fmt.Fprintf(w, "%v: %v\n", name, value)
				}
			}
		},
	)

	http.ListenAndServe(":8090", nil)
}

func example2() {
	listener, err := net.Listen("tcp", ":8090")
	if err != nil {
		log.Fatal("Error listening: ", err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection: ", err)
			continue
		}

		go handleExample2Connection(conn)
	}
}

func handleExample2Connection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Read error: %v", err)
		return
	}

	ackMessage := strings.ToUpper(strings.TrimSpace(message))
	response := fmt.Sprintf("ACK: %s\n", ackMessage)
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("Server write error: %v", err)
		return
	}
}

func example3() {
	http.HandleFunc(
		"/hello",
		func(w http.ResponseWriter, r *http.Request) {
			context := r.Context()

			select {
			case <-time.After(10 * time.Second):
				fmt.Fprintln(w, "Hello!")

			case <-context.Done():
				http.Error(w, context.Err().Error(), http.StatusInternalServerError)
			}
		},
	)

	http.ListenAndServe(":8090", nil)
}
