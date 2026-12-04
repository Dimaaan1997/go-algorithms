package main

import "fmt"

func main() {

	// // prices := []int{3, 3, 5, 0, 0, 3, 1, 4}

	// // result := maxProfit(prices)

	// // fmt.Println(result)

	// myString := "hello "
	// runes := []rune(myString)

	// fmt.Println(string(runes[4]))

	type Writer interface {
		Write (p []byte) (n int, err error)
	}

	type FileWriter struct {
		filename string
	}

	func (f *FileWriter) Write(p []byte) (n int, err error) {
    // реализация записи в файл
    return len(p), nil
    }
	
}
