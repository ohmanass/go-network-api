package main

import (
	"encoding/json"
	"fmt"
	"gonetworkapi/coordinates"
	"io"
	"log"
	"net/http"
)

type Response struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

type Feature struct {
	Type     string   `json:"type"`
	Geometry Geometry `json:"geometry"`
}

type Geometry struct {
	Type        string    `json:"type"`
	Coordinates []float64 `json:"coordinates"`
}

func main() {
	url := "https://api-adresse.data.gouv.fr/search/?q=paris"

	resp, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}



	var result Response
	err = json.Unmarshal(body, &result)
	if err != nil {
		log.Fatal(err)
	}

	if len(result.Features) > 0 {
		lon := result.Features[0].Geometry.Coordinates[0]
		lat := result.Features[0].Geometry.Coordinates[1]

		fmt.Println("Latitude :", lat)
		fmt.Println("Longitude:", lon)
	}
	var lat float64 = 102980
	var lon float64 = 6847973
	coordinates.ConvertToLambert93(lat,lon)

	hypo := coordinates.Hypothenus(lat,lon)
	fmt.Println("\nHypotenus: ", hypo)

	test, err := coordinates.ParseCSV("./network-eligibility.csv")
	fmt.Println(test, err)

	fmt.Println("TESTTTTTT RADIUS")
	coordinates.Radius()
}
