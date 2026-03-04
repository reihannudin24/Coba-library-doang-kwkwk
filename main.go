package main

import (
	"fmt"

	hello_world_lib "github.com/reihannudin24/cuman-hello-world-kok"
)

func main() {

	dpki := hello_world_lib.HelloWorld("This message from dpki : ")
	fmt.Println(dpki)

}
