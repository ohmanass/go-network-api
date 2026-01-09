package coordinates

import (
	//"errors"
	// "bufio"
	"errors"
	"fmt"
	// "os"
	// "strconv"
	// "strings"

	"github.com/yageek/lambertgo"

	// "gonetworkapi/coordinates/coord"
	//"net/http"
	// "io/ioutil"
	// "encoding/json"
)

// Structure in agreement with CSV File
type Operator struct {
	Operateur string     `json:"Operateur"`
	X 	      string    `json:"X"`
	Y         string    `json:"Y"`
	G2        string   	 `json:"2G"` // I use boolean type ( ex: Does SFR is enable to 2G ? Reponse : True )
	G3        string       `json:"3G"`
	G4        string       `json:"4G"`
}

// Create New Operator
func New(operator, x, y, g2, g3, g4 string) (*Operator, error) {
	// Errors handling
	if operator == "" {
		return nil, errors.New("Operateur non specifie")
	}

	if x == "0" || y == "0" {
		return nil, errors.New("Erreur dans la lattitude ou longitude")
	}

	// Operator creation
	op := &Operator{
		Operateur:  operator,
		X: x,
		Y: y,
		G2: g2,
		G3: g3,
		G4: g4,
	}
	return op, nil
}

// Convert position to Lambert93
func ConvertToLambert93(lat, lon float64) {
	var point *lambertgo.Point= &lambertgo.Point{lat,lon,0,lambertgo.Meter}

	// Pick the table
	// var Operators []*Operator = ParseCSV("./network-eligibility.csv")

	// browse the table
	// for index := range Operators {
	// 	point.X = float64(index + 1)
	// 	point.Y = float64(index + 2)
	// }

	// jaffiche la version lambert des 10 premiere lignes pr eviter un terminal surcharge
	

	point.ToWGS84(lambertgo.LambertI)
	point.ToDegree()
	fmt.Printf("Lambert93 => Latitude:%.5f - Longitude:%.5f",point.Y,point.X)
}