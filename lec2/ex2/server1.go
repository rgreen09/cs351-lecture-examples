package main

import (
	"net/rpc"
	"log"
	"net"
)

type Args struct {
	Message string
}

type MessageService int

var messages []string

func (t MessageService) AddMessage(args *Args, reply *int) error {
	log.Println("Added a Message")
	messages = append(messages, args.Message)
	return nil
}

func (t MessageService) GetMessages(args *Args, reply *[]string) error {
	log.Println("Returning Messages", messages)
	*reply = messages // at the address of the reply pointer, we place the messages
	messages = []string{} //once we send the messages to the client, we clear the messages from the server
	return nil
}


func main() {
	arith := new(MessageService)
	rpc.Register(arith)
	rpc.HandleHTTP()
	l, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal("listen error:", err)
	}
	log.Printf("MessageService running on port 1234")
	rpc.Accept(l)
}
