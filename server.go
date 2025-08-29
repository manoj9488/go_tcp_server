package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	fmt.Println("Server listening on port 8080...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			continue
		}
		go handleConnection(conn)
	} 
	

}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	go func (){
		for {
		msg := make([]byte, 1024)
	n,_:=conn.Read(msg)

	fmt.Println(string(msg[:n]))
}
}()
scaner := bufio.NewScanner(os.Stdin)

	for scaner.Scan() {
		text := scaner.Text()
		if text == "bye" {
			os.Exit(0)
		}
		conn.Write([]byte(text) )
	}
}

