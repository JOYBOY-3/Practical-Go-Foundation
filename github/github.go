package main

import (
	"encoding/json"
	"fmt"

	//"io"
	"log"
	"net/http"
	"net/url"
	//"os"
)

func main() {

	demo()

	fmt.Println(githubInfo("tebeka"))

}

func githubInfo(login string) (string, int, error) {
	url := "https://api.github.com/users/" + url.PathEscape(login)
	resp, err := http.Get(url)

	if err != nil {
		return "", 0, err
	}

	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("%#v - %s", url, resp.Status)
	}

	defer resp.Body.Close()

	var r struct { // anonymous struct
		Name    string `json:"name"`
		NumRepo int    `json:"public_repos"`
	}

	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&r); err != nil {
		return "", 0, err
	}

	return r.Name, r.NumRepo, nil
}

func demo() {
	resp, err := http.Get("https://api.github.com/users/joyboy-3")
	if err != nil {
		log.Fatalf("error: %s", err)
		/*
			// Shortcut
			log.Prinf("erro: %s", err)
			os.Exit(1)
		*/
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("error: %s", resp.Status)
	}

	fmt.Printf("content-type: %s\n", resp.Header.Get("Content-Type"))

	/*
		// Copied and give output into your terminal
		if _, err := io.Copy(os.Stdout, resp.Body); err != nil {
			log.Fatal("error: can't copy = %s", err)
		}
	*/

	var r Reply
	dec := json.NewDecoder(resp.Body)

	// Translator
	// fmt.Println(dec)

	if err := dec.Decode(&r); err != nil {
		log.Fatalf("error: can't decode -%s", err)
	}

	// fmt.Println(r)
	fmt.Printf("%#v\n", r) // best to see your struct in complete format

}

type Reply struct {
	Name         string `json:"name"`
	Public_Repos int    `json:"public_repos"`
}

/* JSON 	<-> Go :
true/false 	<-> true/false
string 		<-> string
null 		<-> nil
number 		<-> float64 (by default), float32, int8, int16, int32(Rune), int64, int, uint8(byte), ...
array 		<-> []any ([]interface{}) //(JSON array conatins dynamic type)
object 		<-> map[strint]any, struct

encoding/json API
JSON -> io.Reader -> Go: json.Decoder
JSON -> []byte -> Go: json.Unmarshal
Go -> io.write -> JSON: json.Encoder
Go -> []byte -> JSON: json.Marshal
*/
