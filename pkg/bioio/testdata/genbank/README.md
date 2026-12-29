# GenBank test records

These public records come from NCBI. A test compares their features with the values that Biopython 1.89 reads.

| File | Content | Why |
| --- | --- | --- |
| `U49845.1.gb` | Yeast genes, 5,028 bases | Partial ends and `complement` |
| `NC_012920.1.gb` | Human mitochondrial genome | Circular molecule, a feature across the origin, `/transl_except` |
| `NC_000932.1.gb` | *Arabidopsis thaliana* chloroplast genome | Introns and trans-splicing |
| `KI270302.1.gb` | Human contig | `CONTIG` and no sequence |
| `NP_000509.1.gp` | Human hemoglobin subunit beta | Protein record, `order` |

The download was on 2026-12-29 from `https://eutils.ncbi.nlm.nih.gov/entrez/eutils/efetch.fcgi`, with the parameters `db=nuccore`, `rettype=gb`, and `retmode=text`.
The protein record has `db=protein` and `rettype=gp`. NCBI changes records without a new version number, so a new download can differ.

This command makes `expected.txt` again:

```sh
python3 expected.py KI270302.1.gb NC_000932.1.gb NC_012920.1.gb U49845.1.gb NP_000509.1.gp > expected.txt
```
