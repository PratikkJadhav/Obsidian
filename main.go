package main

import (
	// "fmt"
	"fmt"
	"os"

	reedsolomon "github.com/klauspost/reedsolomon"
)

func main() {
	enc, err := reedsolomon.New(4, 2)
	if err != nil {
		return
	}
	bigfile, _ := os.ReadFile("dummy_10mb.bin")
	split, err := enc.Split(bigfile)

	err = enc.Encode(split)
	ok, _ := enc.Verify(split)
	fmt.Println(ok)

	split[1] = nil
	split[3] = nil

	ok, _ = enc.Verify(split)
	fmt.Println(ok)

	err = enc.ReconstructData(split)

	ok, _ = enc.Verify(split)
	fmt.Println(ok)
}
