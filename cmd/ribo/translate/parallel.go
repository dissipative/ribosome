package translate

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"sync"

	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// Sizes of a parallel run. Its memory depends on these values, on the number of
// workers, and on the longest record, but not on the record count.
const (
	// minParallelSize is the text that gives a gain for one frame. For less text,
	// the start of the goroutines costs more time than it saves.
	minParallelSize = 1 << 20

	blockSize = 64 << 10 // one write to the output, as in a FASTAWriter

	batchCount = 4         // batches between the reader and the workers
	batchSize  = 256 << 10 // text of the records in one batch
	copyLimit  = 4 << 20   // the workers read a longer record from the reader buffer

	unitCount = 4        // units between the splitter and the writer, for each worker
	unitSize  = 64 << 10 // approximate output of one unit
)

// errStopped ends the splitter after an error in the writer.
var errStopped = errors.New("stopped")

// batch holds copies of source records. The reader uses its memory again after
// the workers translated all its units.
type batch struct {
	text    []byte
	records []bioio.FASTARecord // parts of text
	pending sync.WaitGroup      // the splitter and the units that are not translated
}

// unit is the work and the result of one step of a worker: some complete
// records, or a part of one frame of a long record.
type unit struct {
	batch   *batch
	records []bioio.FASTARecord

	// Only for a part of a frame. For complete records, molecule is zero.
	molecule sequence.Molecule
	frame    int
	from, to int // amino acids of the frame

	output []byte // FASTA text of all records before err
	err    error
	done   chan struct{}
}

// pipeline translates records in four steps. One reader copies the records into
// batches, one splitter divides the batches into units, the workers translate the
// units, and one writer writes them. The splitter sends each unit to the workers
// and, in the input order, to the writer.
type pipeline struct {
	opts       options
	translator *sequence.Translator
	reader     *bioio.FASTAReader

	batches []batch
	next    int         // index of the next batch
	filled  chan *batch // batches for the splitter
	readErr error       // valid after the close of filled

	free     chan *unit    // units without work. Their number limits the memory.
	work     chan *unit    // units for the workers
	ordered  chan *unit    // the same units for the writer
	splitErr error         // valid after the close of ordered
	stop     chan struct{} // closed after the end of the writer
}

// checkSize reports whether r holds at least size bytes. The result reads all
// bytes of r. If r ends earlier, the result keeps the error and does not read r
// again.
func checkSize(r io.Reader, size int) (io.Reader, bool) {
	input := bufio.NewReaderSize(r, size)
	text, err := input.Peek(size)
	if err == nil {
		return input, true
	}
	return io.MultiReader(bytes.NewReader(text), failedReader{err}), false
}

// failedReader is the end of a source that returned err.
type failedReader struct{ err error }

func (r failedReader) Read([]byte) (int, error) { return 0, r.err }

// translateParallel is the parallel form of the serial translation. Its output
// and its error are equal for each input. It returns after the first error, and
// the reader can then still wait for its source.
func translateParallel(opts options, translator *sequence.Translator, reader *bioio.FASTAReader, w io.Writer) error {
	units := unitCount * opts.limits.workers
	p := &pipeline{
		opts: opts, translator: translator, reader: reader,
		batches: make([]batch, batchCount),
		filled:  make(chan *batch, batchCount),
		free:    make(chan *unit, units),
		work:    make(chan *unit, units),
		ordered: make(chan *unit, units),
		stop:    make(chan struct{}),
	}
	for range units {
		p.free <- &unit{done: make(chan struct{}, 1)}
	}
	go p.read()
	go p.split()
	for range opts.limits.workers {
		go p.translate()
	}

	output := bufio.NewWriterSize(w, blockSize)
	err := p.write(output)
	close(p.stop)
	if flushErr := output.Flush(); err == nil {
		err = flushErr
	}
	return err
}

// write writes the units in the input order and returns the first error.
func (p *pipeline) write(w *bufio.Writer) error {
	for u := range p.ordered {
		<-u.done
		err := writeBlocks(w, u.output)
		if err == nil {
			err = u.err
		}
		if err != nil {
			return err
		}
		p.free <- u
	}
	return p.splitErr
}

// read copies all records into batches.
func (p *pipeline) read() {
	p.readErr = p.readRecords()
	close(p.filled)
}

func (p *pipeline) readRecords() error {
	var previousID []byte
	previousLine := 0
	b := p.nextBatch(batchSize)
	for {
		record, err := p.reader.Read()
		if err != nil {
			p.sendBatch(b)
			if err == io.EOF {
				return nil
			}
			return readError(err, previousLine, previousID)
		}
		previousID, previousLine = append(previousID[:0], record.ID()...), record.Line

		length := len(record.Header) + len(record.Sequence)
		if len(b.text)+length <= cap(b.text) {
			b.add(record)
			continue
		}
		p.sendBatch(b)
		select {
		case <-p.stop:
			return nil
		default:
		}
		if length <= copyLimit {
			b = p.nextBatch(max(batchSize, length))
			b.add(record)
			continue
		}
		// The next call of Read changes the record.
		long := &batch{records: []bioio.FASTARecord{record}}
		p.sendBatch(long)
		long.pending.Wait()
		b = p.nextBatch(batchSize)
	}
}

// sendBatch sends a batch to the splitter, which receives all batches also
// after an error.
func (p *pipeline) sendBatch(b *batch) {
	b.pending.Add(1)
	p.filled <- b
}

// nextBatch waits for the oldest batch and returns it without records.
func (p *pipeline) nextBatch(size int) *batch {
	b := &p.batches[p.next]
	p.next = (p.next + 1) % len(p.batches)
	b.pending.Wait()
	b.records = b.records[:0]
	if b.text = b.text[:0]; cap(b.text) < size {
		b.text = make([]byte, 0, size)
	}
	return b
}

// add copies a record. The capacity of b.text must be sufficient.
func (b *batch) add(record bioio.FASTARecord) {
	start := len(b.text)
	b.text = append(b.text, record.Header...)
	middle := len(b.text)
	b.text = append(b.text, record.Sequence...)
	record.Header, record.Sequence = b.text[start:middle], b.text[middle:]
	b.records = append(b.records, record)
}

// split divides the batches into units until the first error. It then only
// releases the batches, because the reader can wait for them.
func (p *pipeline) split() {
	var err error
	for b := range p.filled {
		if err == nil {
			if err = p.splitBatch(b); err != nil {
				p.closeUnits(err)
			}
		}
		b.pending.Done()
	}
	if err == nil {
		p.closeUnits(p.readErr)
	}
}

// closeUnits ends the workers and the writer.
func (p *pipeline) closeUnits(err error) {
	p.splitErr = err
	close(p.work)
	close(p.ordered)
}

// splitBatch sends units of similar output size.
func (p *pipeline) splitBatch(b *batch) error {
	first, size := 0, 0 // the records that are not sent, and their output size
	for i, record := range b.records {
		length := p.outputSize(record)
		if length <= 2*unitSize {
			if size += length; size >= unitSize {
				if err := p.sendUnit(b, unit{records: b.records[first : i+1]}); err != nil {
					return err
				}
				first, size = i+1, 0
			}
			continue
		}
		if first < i {
			if err := p.sendUnit(b, unit{records: b.records[first:i]}); err != nil {
				return err
			}
		}
		if err := p.sendLong(b, b.records[i:i+1]); err != nil {
			return err
		}
		first, size = i+1, 0
	}
	if first < len(b.records) {
		return p.sendUnit(b, unit{records: b.records[first:]})
	}
	return nil
}

// sendLong sends one record in parts of its frames. An invalid record gives no
// output, so the check of its bases is complete before the first part.
func (p *pipeline) sendLong(b *batch, record []bioio.FASTARecord) error {
	molecule, err := detectMolecule(record[0])
	if err != nil {
		return err
	}
	for _, frame := range p.opts.Frames {
		length := proteinLength(record[0], frame)
		for from := 0; from == 0 || from < length; from += unitSize {
			part := unit{records: record, molecule: molecule, frame: frame, from: from, to: min(from+unitSize, length)}
			if err := p.sendUnit(b, part); err != nil {
				return err
			}
		}
	}
	return nil
}

// sendUnit sends one unit. It waits while the maximum number of units is in use.
func (p *pipeline) sendUnit(b *batch, content unit) error {
	select {
	case u := <-p.free:
		content.batch, content.output, content.done = b, u.output, u.done
		*u = content
		b.pending.Add(1)
		p.work <- u
		p.ordered <- u
		return nil
	case <-p.stop:
		return errStopped
	}
}
