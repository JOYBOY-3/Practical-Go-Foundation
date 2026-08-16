package main

import (
	"compress/gzip"
	"crypto/sha1"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	sig, err := sha1Sum("http.log.gz")
	if err != nil {
		log.Fatalf("Error: %s", err)
	}
	fmt.Println(sig)
}

// $ cat http.log.gz
func sha1Sum(fileName string) (string, error) {
	file, err := os.Open(fileName) // return a pointer to a File struct, and an error

	// idiom: acquire a resource, check for error, defer release
	if err != nil {
		return "", err
	}

	defer file.Close() // deferred are called in LIFO order

	r, err := gzip.NewReader(file) // Go to the file, get some bytes, decompressedd them and return them
	if err != nil {
		return "", err
	}
	// io.CopyN(os.Stdout, r, 200)    // Show you the uncompressed data

	defer r.Close()

	w := sha1.New() // an wm

	if _, err := io.Copy(w, r); err != nil {
		return "", err
	}

	sig := w.Sum(nil)

	return fmt.Sprintf("%x", sig), nil
}
