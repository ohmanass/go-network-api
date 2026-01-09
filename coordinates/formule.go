package coordinates

import (
	"fmt"
	// "coordinates"
	"math"
	"github.com/yageek/lambertgo"
	"strconv"
)

const R2G = 30000
const R3G = 5000
const R4G = 10000

func Hypothenus(lat, lon float64) float64 {
	hypo := lat*lat + lon*lon
	res := math.Sqrt(hypo)
	return res 
}

func Radius() {
	test, err := ParseCSV("./network-eligibility.csv")

	for i := 0; i < len(test); i++ {
		// Je dois :
		// - calculer delta d ( c'est l'hypotenuse)
		// - verifier que celle ci est superieure ou égale au radius 
		// - gerer le retour 
		c1, err := strconv.ParseFloat(test[i].X, 64)
		c2, err := strconv.ParseFloat(test[i].Y, 64)
		var point *lambertgo.Point= &lambertgo.Point{c1,c2,0,lambertgo.Meter}
		hypo := Hypothenus(point.X, point.Y)

		// on compare d avec radius 3 fois, pour la 2g la 3g et la 4g
		if hypo >= R2G && test[i].G2 == "1" {
			fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : OK", test[i].Operateur, test[i].X, test[i].Y, err)
		}
		fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : KO", test[i].Operateur, test[i].X, test[i].Y, err)
		
		if hypo >= R3G && test[i].G3 == "1" {
			fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : OK", test[i].Operateur, test[i].X, test[i].Y, err)
		}
		fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : KO", test[i].Operateur, test[i].X, test[i].Y, err)
	
		if hypo >= R4G && test[i].G4 == "1" {
			fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : OK", test[i].Operateur, test[i].X, test[i].Y, err)
		}
		fmt.Println("Opérateur: %s, lattitude: %s longitude: %s => Status : KO", test[i].Operateur, test[i].X, test[i].Y, err)
	}
}