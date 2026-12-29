package benchmark

import "fmt"

// Ownership modes in case names.
const (
	// modeConstruct validates the input and returns a sequence value.
	modeConstruct = "construct"
	// modeNew returns a new output and keeps the operand unchanged.
	modeNew = "new"
	// modeInPlace changes the operand and returns it.
	modeInPlace = "inplace"
	// modeReadOnly returns a scalar and keeps the operand unchanged.
	modeReadOnly = "readonly"
	// modeRetain returns every record with its full ID and sequence.
	modeRetain = "retain"
	// modeDiscard keeps only record and base counts.
	modeDiscard = "discard"
)

// measuredOp holds the phases of one measured case.
type measuredOp struct {
	// bytes is the input byte count for b.SetBytes.
	bytes int64
	// check runs the operation once and compares the complete output. It runs before timing.
	check func() error
	// run runs the operation n times. Only run is timed.
	run func(n int) error
	// after checks the operand state after run. It is nil if run keeps the operand unchanged.
	after func(n int) error
}

// opCase is one benchmark case. The case name states the operation,
// the library, the input, and the ownership mode.
type opCase struct {
	Op      string
	Impl    string
	Input   string
	Mode    string
	prepare func() (measuredOp, error)
}

func (c opCase) Sub() string {
	return "impl=" + c.Impl + "/input=" + c.Input + "/mode=" + c.Mode
}

func (c opCase) Name() string {
	return c.Op + "/" + c.Sub()
}

func sequenceCases(build func(seqInput) []opCase) []opCase {
	var cases []opCase
	for _, in := range seqInputs {
		cases = append(cases, build(in)...)
	}
	return cases
}

func fixtureCases(build func(fastaFixture) []opCase) []opCase {
	var cases []opCase
	for _, f := range fastaFixtures {
		cases = append(cases, build(f)...)
	}
	return cases
}

// allCases returns every benchmark case in benchmark order.
func allCases() []opCase {
	var cases []opCase
	for _, build := range []func(seqInput) []opCase{
		newDNACases, newRNACases,
		complementCases, complementInPlaceCases,
		reverseComplementCases, reverseComplementInPlaceCases,
		gcCases, translateCases, sixFrameCases,
	} {
		cases = append(cases, sequenceCases(build)...)
	}
	for _, build := range []func(fastaFixture) []opCase{
		fastaReadFileCases, fastaParseBytesCases, fastaDiscardOnlyCases,
	} {
		cases = append(cases, fixtureCases(build)...)
	}
	return cases
}

// prepareInput validates the input and computes the reference output for src.
func prepareInput(in seqInput, reference func(string) (string, error), src string) (string, error) {
	if err := in.validate(); err != nil {
		return "", err
	}
	want, err := reference(src)
	if err != nil {
		return "", fmt.Errorf("input %s: %w", in.Name, err)
	}
	return want, nil
}
