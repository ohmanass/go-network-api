package coordinates

import(
	"os"
	"bufio"
	"strings"
	"fmt"
)

// Parse our .csv File to recover each information
func ParseCSV(path string) ([]Operator, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var Ops []Operator

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Datas extraction
		line = strings.TrimSpace(line)
		line = strings.Trim(line, `"`)
		line = strings.TrimSuffix(line, ",")

		parts := strings.Split(line, ",")
		if len(parts) != 6 {
			return nil, fmt.Errorf("ligne invalide : %s", line)
		}

		// Split line into unic data
		op := parts[0]
		x := parts[1]
		y := parts[2]
		g2 := parts[3]
		g3 := parts[4]
		g4 := parts[5]

		// Creation/integration of our data
		operator, err := New(op, x, y, g2, g3, g4)
		if err != nil {
			return nil, err
		}

		Ops = append(Ops, *operator)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return Ops, nil
}