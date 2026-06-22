package main

import (
	// "fmt"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	reedsolomon "github.com/klauspost/reedsolomon"
)

type Metadata struct {
	Size int
}

func Put(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	file, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	filesize := len(file)
	enc, err := reedsolomon.New(4, 2)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	split, err := enc.Split(file)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	err = enc.Encode(split)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}
	for i := range 6 {
		folderPath := fmt.Sprintf("./data/shard%d", i)
		filePath := fmt.Sprintf("./data/shard%d/%s", i, key)

		err := os.MkdirAll(folderPath, 0755)
		if err != nil {
			http.Error(w, "Failed to read body", http.StatusInternalServerError)
			return
		}
		os.WriteFile(filePath, split[i], 0644)
	}

	meta := Metadata{
		Size: filesize,
	}

	metaFileName := fmt.Sprintf("./data/%s.meta", key)
	metaBytes, _ := json.Marshal(meta)
	os.WriteFile(metaFileName, metaBytes, 0644)

	w.WriteHeader(http.StatusCreated)
}

func Get(w http.ResponseWriter, r *http.Request) {
	enc, err := reedsolomon.New(4, 2)
	data := make([][]byte, 6)
	key := r.PathValue("key")
	metaFileName := fmt.Sprintf("./data/%s.meta", key)

	metaBytes, err := os.ReadFile(metaFileName)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	var meta Metadata
	err = json.Unmarshal(metaBytes, &meta)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	for i := range 6 {
		filePath := fmt.Sprintf("./data/shard%d/%s", i, key)

		shardbytes, err := os.ReadFile(filePath)
		if err != nil {
			data[i] = nil
			continue
		} else {
			data[i] = shardbytes
		}
	}

	err = enc.ReconstructData(data)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	enc.Join(w, data, meta.Size)
}

func main() {

	//baremetal reedsolomon implementation
	// enc, err := reedsolomon.New(4, 2)
	// if err != nil {
	// 	return
	// }
	// bigfile, _ := os.ReadFile("dummy_10mb.bin")
	// split, err := enc.Split(bigfile)

	// err = enc.Encode(split)
	// ok, _ := enc.Verify(split)
	// fmt.Println(ok)

	// split[1] = nil
	// split[3] = nil

	// ok, _ = enc.Verify(split)
	// fmt.Println(ok)

	// err = enc.ReconstructData(split)

	// ok, _ = enc.Verify(split)
	// fmt.Println(ok)

	//api

	router := http.NewServeMux()

	router.HandleFunc("PUT /obj/{key}", Put)
	router.HandleFunc("GET /obj/{key}", Get)

	err := http.ListenAndServe(":8000", router)
	if err != nil {
		log.Fatal(err)
	}
}
