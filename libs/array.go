package libs

import (
	"fmt"
)

func cetakArray() {
	array := [3]string{"yongki1", "yongki2", "yongki3"}
	fmt.Println("Hasil array:", array)
}

type Person struct {
	Name   string
	Age    int
	Tall   string
	Gender string
}

var person1 Person
var profile Person

func cetakPerson() {

	fmt.Println("Fill your name:")
	fmt.Scanln(&person1.Name)
	fmt.Println("Fill your Age:")
	fmt.Scanln(&person1.Age)
	fmt.Println("Fill your Tall:")
	fmt.Scanln(&person1.Tall)
	fmt.Println("Fill your Gender:")
	fmt.Scanln(&person1.Gender)
	fmt.Println("Profile:", person1.Name)

	fmt.Println()
}
