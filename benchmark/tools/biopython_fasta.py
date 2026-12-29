"""Translate or reverse-complement a FASTA file with Biopython.

usage: biopython_fasta.py translate <frame> <input> <output>
       biopython_fasta.py revcomp <input> <output>

<frame> is 1, 2, 3, -1, -2, -3, or 6 for all six frames. The output has the
headers and the line width of "ribo translate --append-frame --line-width=60".
The script uses SimpleFastaParser and the functions of Bio.Seq for strings,
because they do less work than SeqRecord objects.
"""

import sys

from Bio.Seq import reverse_complement, translate
from Bio.SeqIO.FastaIO import SimpleFastaParser


def write(output, header, sequence):
    lines = [sequence[i : i + 60] for i in range(0, len(sequence), 60)] or [""]
    output.write(f">{header}\n" + "\n".join(lines) + "\n")


def translate_records(frames, records, output):
    for title, sequence in records:
        name, space, description = title.partition(" ")
        reverse = reverse_complement(sequence) if frames[-1] < 0 else None
        for frame in frames:
            strand = sequence if frame > 0 else reverse
            start = abs(frame) - 1
            # Biopython gives a warning for a partial codon at the end.
            end = len(strand) - (len(strand) - start) % 3
            protein = translate(strand[start:end], table=1)
            write(output, f"{name}_frame={frame}{space}{description}", protein)


def main(arguments):
    operation, *options, source, destination = arguments
    with open(source) as records, open(destination, "w") as output:
        if operation == "translate":
            frames = [1, 2, 3, -1, -2, -3] if options == ["6"] else [int(options[0])]
            translate_records(frames, SimpleFastaParser(records), output)
        else:
            for title, sequence in SimpleFastaParser(records):
                write(output, title, reverse_complement(sequence))


main(sys.argv[1:])
