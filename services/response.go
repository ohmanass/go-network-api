package http

import (
	"fmt"
	"net/http"
	"io"
	"io/ioutil"
	"log"
)

type JsonResponse struct {
}

func Get() {
	res, err := http.Get("https://data.geopf.fr/geocodage/search?q=73AvenuedeParisSaint-Mandé")
	if err != nil {
		log.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s", body)
}


func Test() {
    resp, err := http.Get("https://data.geopf.fr/geocodage/search?q=paris")
    if err != nil {
        fmt.Println("No response from request")
    }
    defer resp.Body.Close()
    body, err := ioutil.ReadAll(resp.Body)
	fmt.Println(string(body))
}