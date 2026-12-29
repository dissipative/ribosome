"""Writes expected.txt with Biopython 1.89, a separate GenBank parser.

usage: python3 expected.py FILE... > expected.txt

Each line has a file name, the number of features, the number of qualifiers, and
the SHA-256 checksum of the feature table in the form of feature_text.
"""

import hashlib
import os
import re
import sys

from Bio import SeqIO
from Bio.SeqFeature import AfterPosition, BeforePosition


def mark(position):
    return "<" if isinstance(position, BeforePosition) else ">" if isinstance(position, AfterPosition) else ""


def feature_text(feature):
    """Returns the key, the parts in reading order, and the values of each qualifier name."""
    lines = [feature.type]
    for p in feature.location.parts:
        lines.append(f"{mark(p.start)}{int(p.start)} {mark(p.end)}{int(p.end)} {'-' if p.strand == -1 else '+'}")
    for name, values in feature.qualifiers.items():
        gap = "" if name == "translation" else " "
        lines.append(name + "=" + "|".join(re.sub(r"\s+", gap, value) for value in values))
    return "\n".join(lines) + "\n"


for path in sys.argv[1:]:
    record = SeqIO.read(path, "genbank")
    text = "".join(map(feature_text, record.features))
    qualifiers = sum(len(values) for f in record.features for values in f.qualifiers.values())
    print(os.path.basename(path), len(record.features), qualifiers, hashlib.sha256(text.encode()).hexdigest())
