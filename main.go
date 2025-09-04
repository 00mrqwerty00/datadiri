/**package main

import "fmt"

func main() {

	var value1 int
	var value2 int
	var results int

	fmt.Println("Simple Calculator")
	fmt.Println("1. Increase")
	fmt.Println("2. Substraction")
	fmt.Println("Choose one:")
	fmt.Scanln(&results)

	if results == 1 {
		fmt.Println("(Mode Increase)\nInput your number:")
		fmt.Scanln(&value1)
		fmt.Println("Input your number")
		fmt.Scanln(&value2)
		fmt.Println("Results:", value1+value2)
	} else if results == 2 {
		fmt.Println("(Mode Subtraction)\nInput your number")
		fmt.Scanln(&value1)
		fmt.Println("Input your number")
		fmt.Scanln(&value2)
		fmt.Println("Results:", value1-value2)
	}
}**/

package main

import "github.com/00mrqwerty00/datadiri/libs"

func main() {
	libs.cetakTodo()
}
