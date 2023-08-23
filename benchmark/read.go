package benchmark

import (
	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/shenwei356/bio/seqio/fastx"
	"io"
	"log"
)

// https://bioinf.shenwei.me/seqkit/benchmark/
// small sets for Go benchmarks are obtained by `head -n 10000 <set name>.fa > <set name>_small.fas`
const smallSetA = "datasets/dataset_A_small.fas"
const smallSetB = "datasets/dataset_B_small.fas"

func readBioIO(filename string) {
	_, err := bioio.ReadFile(filename, bioio.Fasta)
	if err != nil {
		log.Fatal(err)
	}
}

func readFastx(filename string) {
	reader, err := fastx.NewDefaultReader(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer reader.Close()

	for {
		_, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}
	}
}
