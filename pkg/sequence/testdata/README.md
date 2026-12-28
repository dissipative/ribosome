# Arthropod COI test data

These files hold four partial COI genes from NCBI Nucleotide and their published proteins.
Each gene has 658 bases. NCBI records frame 2 and genetic code 5 (invertebrate mitochondrial) for each one.

| Accession | Protein | Organism |
| --- | --- | --- |
| [PX894627.1](https://www.ncbi.nlm.nih.gov/nuccore/PX894627.1) | YEH78702.1 | *Ubristes mirabilissimus* |
| [PX894620.1](https://www.ncbi.nlm.nih.gov/nuccore/PX894620.1) | YEH78697.1 | *Ceriana willistoni* |
| [PX894618.1](https://www.ncbi.nlm.nih.gov/nuccore/PX894618.1) | YEH78695.1 | *Sphiximorpha subsessilis* |
| [PX894617.1](https://www.ncbi.nlm.nih.gov/nuccore/PX894617.1) | YEH78694.1 | *Ceriana conopsoides* |

- `arthropod_coi.fasta` holds the nucleotide records, retrieved with NCBI EFetch on 2026-05-01. A second retrieval on 2026-12-28 gave equal sequences.
- `arthropod_coi_proteins.fasta` holds the EFetch output for `rettype=fasta_cds_aa` from 2026-12-28, without blank lines.

The proteins come from NCBI and not from this library. They are an independent reference for the frame, the strand, and the genetic code.
