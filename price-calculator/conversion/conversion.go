package conversion

import (
	"errors"
	"strconv"
)

func StringsToFloats(strs []string) ([]float64, error) {

	var floats []float64

	for _, strVal := range strs {
		floatPrice, err := strconv.ParseFloat(strVal, 64)

		if err != nil {
			return nil, errors.New("Failed to convert")
		}

		floats = append(floats, floatPrice)
	}

	return floats, nil
}
