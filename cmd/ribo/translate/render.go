package translate

import (
	"bufio"

	"github.com/dissipative/ribosome/cmd/ribo/internal/cli"
	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/dissipative/ribosome/pkg/sequence"
)

// outputSize returns the approximate output size of a record.
func (p *pipeline) outputSize(record bioio.FASTARecord) int {
	size := len(record.Header) + len(record.Sequence)/3 + 3
	if p.opts.LineWidth > 0 {
		size += len(record.Sequence) / 3 / p.opts.LineWidth
	}
	return size * len(p.opts.Frames)
}

// translate is the loop of one worker.
func (p *pipeline) translate() {
	for u := range p.work {
		u.output, u.err = p.appendUnit(u.output[:0], u)
		u.batch.pending.Done()
		u.done <- struct{}{}
	}
}

// appendUnit appends the FASTA text of a unit to dst.
func (p *pipeline) appendUnit(dst []byte, u *unit) ([]byte, error) {
	if u.molecule != 0 {
		return p.appendPart(dst, u.records[0], u.molecule, u.frame, u.from, u.to)
	}
	for _, record := range u.records {
		molecule, err := cli.Molecule(record)
		if err != nil {
			return dst, err
		}
		for _, frame := range p.opts.Frames {
			dst, err = p.appendPart(dst, record, molecule, frame, 0, proteinLength(record, frame))
			if err != nil {
				return dst, err
			}
		}
	}
	return dst, nil
}

// appendPart appends the amino acids from:to of a frame in the format of a
// FASTAWriter. The part from zero starts with the header, and each part ends
// with a line feed only if its last line is complete.
func (p *pipeline) appendPart(dst []byte, record bioio.FASTARecord, molecule sequence.Molecule, frame, from, to int) ([]byte, error) {
	if from == 0 {
		dst = append(dst, '>')
		if p.opts.AppendFrame {
			dst = appendFrameHeader(dst, record, frame)
		} else {
			dst = append(dst, record.Header...)
		}
		dst = append(dst, '\n')
	}

	length, width := proteinLength(record, frame), p.opts.LineWidth
	if length == 0 {
		return append(dst, '\n'), nil
	}
	for from < to {
		end := to
		if width > 0 {
			end = min(to, from-from%width+width)
		}
		// Each line is frame 1 or -1 of the bases that it needs.
		var err error
		if frame > 0 {
			start := frame - 1
			dst, err = p.translator.AppendTranslateFrame(dst, record.Sequence[start+3*from:start+3*end], molecule, 1)
		} else {
			start := len(record.Sequence) + frame + 1
			dst, err = p.translator.AppendTranslateFrame(dst, record.Sequence[start-3*end:start-3*from], molecule, -1)
		}
		if err != nil {
			return dst, err
		}
		if from = end; from == length || width > 0 && from%width == 0 {
			dst = append(dst, '\n')
		}
	}
	return dst, nil
}

// proteinLength returns the number of complete codons in a frame.
func proteinLength(record bioio.FASTARecord, frame int) int {
	return max(0, len(record.Sequence)-max(frame, -frame)+1) / 3
}

// writeBlocks writes text in the blocks of the serial translation. If the input
// and the output are both invalid, the command then reports the same error.
// Only for a line longer than two blocks, the serial translation has other blocks.
func writeBlocks(w *bufio.Writer, text []byte) error {
	for len(text) > blockSize {
		if _, err := w.Write(text[:blockSize]); err != nil {
			return err
		}
		text = text[blockSize:]
	}
	_, err := w.Write(text)
	return err
}
