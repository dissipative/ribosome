package benchmark

import (
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"github.com/dissipative/ribosome/pkg/sequence"
	"github.com/shenwei356/bio/seq"
)

//lint:file-ignore U1000 The assignments to these variables keep the measured results observable.

// Result variables keep the measured results observable.
var (
	sinkDNA      sequence.DNASequence
	sinkRNA      sequence.RNASequence
	sinkProtein  sequence.ProteinSequence
	sinkFloat    float64
	sinkBio      *seq.Seq
	sinkRecords  []record.Record
	sinkRetained []retainedRecord
	sinkCount    int
	sinkFrames   [6][]byte
	sinkBioSix   [6]*seq.Seq
)
