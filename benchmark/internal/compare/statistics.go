package compare

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sort"
)

// Statistic describes the samples of one case.
type Statistic struct {
	Median, Min, Max float64
}

// Format returns the median, with the minimum and the maximum in parentheses.
func (s Statistic) Format(verb string) string {
	return fmt.Sprintf(verb+" ("+verb+" to "+verb+")", s.Median, s.Min, s.Max)
}

// Collect returns the statistic of one value of all samples.
func Collect[T any](samples []T, value func(T) float64) Statistic {
	values := make([]float64, len(samples))
	for i, sample := range samples {
		values[i] = value(sample)
	}
	sort.Float64s(values)
	n := len(values)
	return Statistic{Median: (values[(n-1)/2] + values[n/2]) / 2, Min: values[0], Max: values[n-1]}
}

// Checksum returns the SHA-256 checksum and the size of a file.
func Checksum(name string) (sum string, size int64, err error) {
	f, err := os.Open(name)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), size, err
}
