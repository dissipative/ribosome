package translate

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/iotest"
	"time"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
)

// threadCounts are the worker counts of the tests. They do not depend on
// the CPU count of the machine.
var threadCounts = []int{2, 3, 8}

// checkThreads compares each parallel setting with the serial translation. The
// serial translation has independent expected results in the tests above.
func checkThreads(t *testing.T, opts options, input func() io.Reader, output func() io.Writer) {
	t.Helper()
	run := func(threads int) (string, error) {
		opts.limits.workers = threads // also for a small input, and for all CPUs
		var text bytes.Buffer
		w := io.Writer(&text)
		if output != nil {
			w = io.MultiWriter(output(), &text)
		}
		err := translate(opts, input(), w)
		return text.String(), err
	}
	want, wantErr := run(1)
	for _, threads := range threadCounts {
		got, err := run(threads)
		if fmt.Sprint(err) != fmt.Sprint(wantErr) {
			t.Errorf("%d threads: got error %v, want %v", threads, err, wantErr)
		}
		if got != want {
			t.Errorf("%d threads: the output of %d bytes is different from the %d bytes of one thread", threads, len(got), len(want))
		}
	}
}

// fastaText returns records with the given numbers of bases. The bases of all
// records are different parts of one pseudo-random text.
func fastaText(lengths ...int) string {
	var text strings.Builder
	state := uint32(1)
	for i, length := range lengths {
		alphabet := []string{"ACGT", "ACGU", "acgtACGTRYN-"}[i%3]
		fmt.Fprintf(&text, ">r%d  record of %d bases", i, length)
		for position := range length {
			if position%70 == 0 {
				text.WriteByte('\n')
			}
			state = state*1664525 + 1013904223
			text.WriteByte(alphabet[int(state>>16)%len(alphabet)])
		}
		text.WriteByte('\n')
	}
	return text.String()
}

// repeatLengths returns the lengths count times.
func repeatLengths(count int, lengths ...int) []int {
	var result []int
	for range count {
		result = append(result, lengths...)
	}
	return result
}

func TestThreadsOutput(t *testing.T) {
	mitochondrial, err := os.ReadFile(mitochondria)
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string]string{
		"empty":                   "",
		"one record":              ">a\nATG\n",
		"no bases":                strings.Repeat(">a\n>b\n\n>c x\n", 40_000),
		"shortest frames":         fastaText(repeatLengths(3_000, 0, 1, 2, 3, 4, 5, 6, 7, 8)...),
		"many short records":      fastaText(repeatLengths(12_000, 9, 30, 0, 21)...),
		"many genes":              fastaText(repeatLengths(400, 150, 1_200, 450)...),
		"long and short":          fastaText(500_000, 5, 300_001, 0, 300_002, 90_000, 300_000),
		"part borders":            fastaText(3*unitSize-1, 3*unitSize, 3*unitSize+1, 3*unitSize+2, 6*unitSize, 6*unitSize+4),
		"header above unit size":  ">" + strings.Repeat("h", 5*unitSize) + "\nATGTTT\n>b\nATG\n",
		"mitochondrial sequences": strings.Repeat(string(mitochondrial), 4),
	}
	settings := []options{
		{Table: 1, Frames: cli.Frames{1}, LineWidth: 60},
		{Table: 5, Frames: cli.Frames{1, 2, 3, -1, -2, -3}, LineWidth: 60, AppendFrame: true},
		{Table: 1, Frames: cli.Frames{-2, 3}, LineWidth: 0},
		{Table: 1, Frames: cli.Frames{-3, 2}, LineWidth: 7},
		{Table: 1, Frames: cli.Frames{-1}, LineWidth: 1},
		{Table: 1, Frames: cli.Frames{3, -3}, LineWidth: unitSize + 1},
	}
	for name, input := range inputs {
		for _, opts := range settings {
			t.Run(fmt.Sprintf("%s, frames %v, width %d", name, opts.Frames, opts.LineWidth), func(t *testing.T) {
				t.Parallel()
				checkThreads(t, opts, func() io.Reader { return strings.NewReader(input) }, nil)
			})
		}
	}
}

// TestThreadsLongRecord checks records that the workers read from the buffer
// of the reader.
func TestThreadsLongRecord(t *testing.T) {
	input := fastaText(100, copyLimit+1, 100, copyLimit-20, copyLimit+2)
	for _, opts := range []options{
		{Table: 1, Frames: cli.Frames{1, -3}, LineWidth: 60},
		{Table: 1, Frames: cli.Frames{-2}, LineWidth: 0},
	} {
		t.Run(fmt.Sprintf("width %d", opts.LineWidth), func(t *testing.T) {
			t.Parallel()
			checkThreads(t, opts, func() io.Reader { return strings.NewReader(input) }, nil)
		})
	}
}

func TestThreadsErrors(t *testing.T) {
	short := fastaText(repeatLengths(1_500, 300)...) // more than one batch
	long := fastaText(500_000)
	overCopy := fastaText(copyLimit + 1)
	cause := errors.New("lost connection")
	const mixed, symbol = ">mixed x\nATG\nAUG\n", ">symbol x\nATG\nAT*\n"
	tests := []struct {
		name   string
		input  string
		source error // the error after the input
	}{
		{"T and U in the first record", mixed + short, nil},
		{"T and U after short records", short + mixed + short, nil},
		{"T and U at the end of the input", short + mixed, nil},
		{"T and U in a long record", short + long + "U\n" + short, nil},
		{"T and U in a record above the copy limit", short + overCopy + "U\n" + short, nil},
		{"invalid symbol in the first record", symbol + short, nil},
		{"invalid symbol after short records", short + symbol + short, nil},
		{"invalid symbol in a long record", short + long + "?\n" + short, nil},
		{"invalid symbol after a record above the copy limit", overCopy + symbol, nil},
		{"empty header", short + ">\nATG\n", nil},
		{"text before the first header", "ATG\n" + short, nil},
		{"T and U before an invalid symbol", short + mixed + symbol, nil},
		{"T and U in a long record before an invalid symbol", long + "U\n" + symbol, nil},
		{"invalid symbol before T and U", short + symbol + mixed, nil},
		{"two records with T and U", short + mixed + ">other\nUT\n", nil},
		{"source error in the first record", ">a\nATG", cause},
		{"source error after short records", short + ">a", cause},
		{"source error after a long record", long, cause},
		{"T and U before a source error", short + mixed + ">a", cause},
	}
	outputs := map[string]func() io.Writer{
		"complete output":     nil,
		"error at the start":  func() io.Writer { return &limitedWriter{0, syscall.ENOSPC} },
		"error in the middle": func() io.Writer { return &limitedWriter{100_000, syscall.ENOSPC} },
	}
	opts := options{Table: 1, Frames: cli.Frames{1, -1}, LineWidth: 60}
	for _, tc := range tests {
		for name, output := range outputs {
			t.Run(tc.name+", "+name, func(t *testing.T) {
				t.Parallel()
				input := func() io.Reader {
					if tc.source != nil {
						return io.MultiReader(strings.NewReader(tc.input), iotest.ErrReader(tc.source))
					}
					return strings.NewReader(tc.input)
				}
				checkThreads(t, opts, input, output)
			})
		}
	}
}

// TestThreadsWriteError checks each output size around the block borders. The
// serial translation finds an output error only when a later byte needs the block.
func TestThreadsWriteError(t *testing.T) {
	opts := options{Table: 1, Frames: cli.Frames{1}, LineWidth: 60}
	for _, size := range []int{5*blockSize - 1, 5 * blockSize, 5*blockSize + 1, 6*blockSize - 1, 6 * blockSize, 6*blockSize + 1} {
		// The output of a record has four bytes more than its header text.
		valid := strings.Repeat(">"+strings.Repeat("h", 96)+"\nATG\n", size/100-1) +
			">" + strings.Repeat("h", 96+size%100) + "\nATG\n"
		for _, limit := range []int{0, blockSize, 5*blockSize - 1, 5 * blockSize, 6*blockSize - 1, 6 * blockSize} {
			for name, input := range map[string]string{"valid input": valid, "invalid input": valid + ">b\n?\n"} {
				t.Run(fmt.Sprintf("%s, output of %d bytes, limit %d", name, size, limit), func(t *testing.T) {
					checkThreads(t, opts, func() io.Reader { return strings.NewReader(input) },
						func() io.Writer { return &limitedWriter{limit, syscall.ENOSPC} })
				})
			}
		}
	}
}

// TestThreadsErrorWithoutInput checks that an output error ends the command
// while the reader waits for a source that sends no more data.
func TestThreadsErrorWithoutInput(t *testing.T) {
	source, producer := io.Pipe()
	defer producer.Close()
	go io.WriteString(producer, fastaText(repeatLengths(10_000, 600)...))

	result := make(chan error, 1)
	go func() {
		opts := options{Table: 1, Frames: cli.Frames{1}, LineWidth: 60, limits: limits{workers: 4}}
		result <- translate(opts, source, &limitedWriter{0, syscall.ENOSPC})
	}()
	select {
	case err := <-result:
		if err != syscall.ENOSPC {
			t.Errorf("got error %v, want %v", err, syscall.ENOSPC)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the command waits for the source")
	}
}

// countingReader counts the bytes that a goroutine reads.
type countingReader struct {
	io.Reader
	count atomic.Int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.count.Add(int64(n))
	return n, err
}

// TestThreadsStop checks that all goroutines end after an error, and that they
// do not read the complete input.
func TestThreadsStop(t *testing.T) {
	const count = 100_000
	record := ">a\n" + strings.Repeat("ATG", 1000) + "\n"
	for name, tc := range map[string]struct {
		prefix string
		output io.Writer
	}{
		"output error":             {"", &limitedWriter{0, syscall.ENOSPC}},
		"T and U":                  {">mixed\nTU\n", io.Discard},
		"T and U in a long record": {">mixed\nU" + strings.Repeat("ATG", unitSize) + "\n", io.Discard},
	} {
		t.Run(name, func(t *testing.T) {
			before := runtime.NumGoroutine()
			input := &countingReader{Reader: io.MultiReader(strings.NewReader(tc.prefix), &repeatedRecord{record: record, count: count})}
			opts := options{Table: 1, Frames: cli.Frames{1, 2, 3, -1, -2, -3}, LineWidth: 60, limits: limits{workers: 2}}
			if err := translate(opts, input, tc.output); err == nil {
				t.Error("got no error")
			}
			for deadline := time.Now().Add(20 * time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("%d goroutines did not end", runtime.NumGoroutine()-before)
				}
			}
			if read := input.count.Load(); read > int64(count*len(record)/10) {
				t.Errorf("the command read %d bytes after the error", read)
			}
		})
	}
}

// TestThreadsSmallInput checks the source of an input without goroutines. A
// terminal, for example, sends new data after its first io.EOF.
func TestThreadsSmallInput(t *testing.T) {
	const limit = 1000
	for _, size := range []int{0, 5, limit - 1, limit, limit + 1} {
		text := strings.Repeat("A", size)
		source := &endedReader{text: text}
		input, parallel := checkSize(source, limit)
		if parallel != (size >= limit) {
			t.Errorf("%d bytes: parallel is %v", size, parallel)
		}
		got, err := io.ReadAll(input)
		if string(got) != text || err != nil || source.ends != 1 {
			t.Errorf("%d bytes: got %d bytes, error %v, and %d ends of the source", size, len(got), err, source.ends)
		}
	}
}

// endedReader counts how often it returned io.EOF.
type endedReader struct {
	text string
	ends int
}

func (r *endedReader) Read(p []byte) (int, error) {
	if r.text == "" {
		r.ends++
		return 0, io.EOF
	}
	n := copy(p, r.text)
	r.text = r.text[n:]
	return n, nil
}

func TestThreadLimits(t *testing.T) {
	tests := []struct {
		args          string
		available     int
		cpus, workers int
	}{
		{"", 8, 1, 1},
		{"-f 6", 8, 1, 1},
		{"--threads=1 -f 6", 8, 1, 1},
		{"--threads=3 -f 6", 8, 3, 3},
		{"-j 8", 8, 8, 8},
		{"-j 1000000", 8, 8, 8},
		{"-j 4", 1, 1, 1},
		{"--threads=max", 8, 8, 3},
		{"-j max -f 1,-1", 8, 8, 4},
		{"--threads max -f 6", 8, 8, 8},
		{"--threads=max -f 6", 64, 64, 8},
		{"--threads=max -f 6", 4, 4, 4},
		{"--threads=max -f 6", 1, 1, 1},
	}
	for _, tc := range tests {
		opts, _, err := parse(strings.Fields(tc.args))
		if err != nil {
			t.Fatal(err)
		}
		got := opts.Threads.limits(tc.available, len(opts.Frames))
		if want := (limits{tc.cpus, tc.workers, minParallelSize}); got != want {
			t.Errorf("%q with %d CPUs: got %+v, want %+v", tc.args, tc.available, got, want)
		}
	}
}

// TestThreadsOption checks the complete command below and above the size that
// starts the goroutines.
func TestThreadsOption(t *testing.T) {
	cpus := runtime.GOMAXPROCS(0)
	for name, input := range map[string]string{
		"small input": ">a x y\nATGTTTTAA\n",
		"large input": fastaText(repeatLengths(3_000, 400)...),
	} {
		_, want, _ := runText([]string{"-f", "6", "-F"}, input)
		for _, threads := range []string{"1", "2", "64", "max"} {
			code, stdout, stderr := runText([]string{"--threads", threads, "-f", "6", "-F"}, input)
			if code != cli.ExitOK || stdout != want || stderr != "" {
				t.Errorf("%s, --threads %s: exit code %d, %d bytes, stderr %q, want %d bytes", name, threads, code, len(stdout), stderr, len(want))
			}
		}
	}
	if got := runtime.GOMAXPROCS(0); got != cpus {
		t.Errorf("GOMAXPROCS is %d after the command, want %d", got, cpus)
	}
}

// TestThreadsMemory checks that the allocated bytes of a parallel run do not
// depend on the record count.
func TestThreadsMemory(t *testing.T) {
	const threads = 4
	for name, bases := range map[string]int{"short records": 800, "long records": 800_000} {
		t.Run(name, func(t *testing.T) {
			record := ">a description\n" + strings.Repeat("ACGTTGCA", bases/8) + "\n"
			allocated := func(total int) uint64 {
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				opts := options{Table: 1, Frames: cli.Frames{1}, LineWidth: 60, limits: limits{workers: threads}}
				if err := translate(opts, &repeatedRecord{record: record, count: total / bases}, io.Discard); err != nil {
					t.Fatal(err)
				}
				runtime.ReadMemStats(&after)
				return after.TotalAlloc - before.TotalAlloc
			}
			few, many := allocated(8_000_000), allocated(40_000_000)
			t.Logf("allocated bytes: %d for 8 million bases, %d for 40 million bases", few, many)
			if many > few+few/2 {
				t.Errorf("40 million bases allocate %d bytes, and 8 million bases allocate %d", many, few)
			}
		})
	}
}
