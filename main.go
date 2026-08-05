package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	filename := "messages.txt"

	// Open File for reading
	open, err := os.Open(filename)
	if err != nil {
		return
	}

	// Typical closing
	defer func(open *os.File) {
		err := open.Close()
		if err != nil {

		}
	}(open)

	for true {
		// initialize empty buffer of 8 bytes long (for each loop iteration)
		buffer := make([]byte, 8)

		// read file content into buffer, and return count how many bytes were successfully written during reading operation
		bytesReadCount, err := open.Read(buffer)
		if bytesReadCount <= 0 {
			// log.Println("Nothing to read")
			break
		}

		// use slice operation to only print populated values, and avoid zero-bytes
		realData := buffer[:bytesReadCount] // leftOver := buffer[bytesReadCount:]
		fmt.Printf("read: %s\n", string(realData))

		// once reading is complete, break out of program
		//IMPORTANT: this conditional must be last step (after printing), *File.Read() reads x-amount, even if leftover bytes are smaller than expected 8
		if err == io.EOF {
			break
		}
	}
	// Should exit program
	return
}
