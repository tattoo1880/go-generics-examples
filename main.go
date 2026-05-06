package main

import (
	"fmt"

	"github.com/tattoo1880/go-generics-examples/internal"
)

func main() {
	box := internal.Box[int]{Value: 42}
	fmt.Println(box.MyGet())

	box2 := internal.Box[string]{Value: "hellos"}
	fmt.Println(box2.MyGet())

	newBox := internal.NewBox[string]("world")
	fmt.Println(newBox.MyGet())
}
