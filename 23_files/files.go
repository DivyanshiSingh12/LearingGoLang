package main

import (
	"fmt"
	"os"
)

func main() {

	// f, err := os.Open("test.txt")
	// if err != nil {
	// 	//log the error
	// 	panic(err)
	// }

	// fileInfo, err := f.Stat()
	// if err != nil {
	// 	panic(err)
	// }

	//Information about the file
	// fmt.Println("file name:", fileInfo.Name())
	// fmt.Println("file or folder:", fileInfo.IsDir())
	// fmt.Println("file size:", fileInfo.Size())
	// fmt.Println("file mode:", fileInfo.Mode())
	// fmt.Println("file modified at:", fileInfo.ModTime())

	//Read the file

	// f, err := os.Open("test.txt")
	// if err != nil {
	// 	panic(err)
	// }

	// defer f.Close()

	// buf := make([]byte, 12)
	// d, err := f.Read(buf)
	// if err != nil {
	// 	panic(err)
	// }

	// for i := 0; i < len(buf); i++ {
	// 	println("data", d, string(buf[i]))
	// }

	//println("data", d, buf)

	// data, err := os.ReadFile("test.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(string(data))
	//This is not the best practice

	//Read Folders

	dir, err := os.Open(".")
	if err != nil {
		panic(err)
	}

	defer dir.Close()

	folderinfo, err := dir.ReadDir(-1)
	for _, fi := range folderinfo{
		fmt.Println(fi.Name())
	}
	err != nil {
		panic(err)
	}




}
