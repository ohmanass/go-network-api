package coordinates

import "math"

func Hypothenus(lat, lon float64) float64 {
	hypo := lat*lat + lon*lon
	res := math.Sqrt(hypo)
	return res 
}