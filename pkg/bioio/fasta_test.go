package bioio

import (
	"bytes"
	"github.com/dissipative/ribosome/pkg/bioio/record"
	"io"
	"reflect"
	"strings"
	"testing"
)

var inputSimple = `>sequence1
ATGCGAATTCAG
>sequence2
ATGGCACTGA
>sequence3
ATGCGTAGCATCAG`

var inputMultiline = `>sequence1
ATGCGAATTCAG
ATGGCACTGA
>sequence2
ATGGCACTGA
ATGCGTAGCATCAG
>sequence3
ATGCGTAGCATCAG

ATGCGAATTCAG`

// got from here: https://github.com/shenwei356/bio/blob/6ba22ebfc592fc16122ecab092927069937c76be/seqio/fastx/test.fa
var inputComplicated = `>test <trap> ab > cd
UACACUGUGGAUCCGGUGAGGUAGUAGGUUGUAUAGUUUGGAAUAUUACCACCGGUGAAC
UAUGCAAUUUUCUACCUUACCGGAGACAGAACUCUUCGA
>cel-lin-4 MI0000002 Caenorhabditis elegans lin-4 stem-loop
AUGCUUCCGGCCUGUUCCCUGAGACCUCAAGUGUGAGUGUACUAUUGAUGCUUCACACCU
GGGCUCUCCGGGUACCAGGACGGUUUGAGCAGAU
>cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop
CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGC
GGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAA
CAAGGUUUCCGUAGGUGAACUGCGGA
>record with no sequence
>U51103.1.1480 Bacteria;Proteobacteria;Gammaproteobacteria;Xanthomonadales;Xanthomonadaceae;Thermomonas;denitrifying Fe<II>-oxidizing bacterium
UGGCGGCAGGCCUAACACAUGCAAGUCGAACGGCAGCACAGCAGAGCUUGCUCUGUGGGUGGCGAGUGGCGGACGGGUGA
GGAAUACAUGGGAAUCUGCCCAGUCGUGGGGGAUAACGUAUGGAAACGUACGCUAAUACCGCAUGCGCCCUUUGGGGGAA
>cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop
CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGC
GGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAA
CAAGGUUUCCGUAGGUGAACUGCGGA
`

func Test_readFASTA(t *testing.T) {
	tests := []struct {
		name    string
		file    io.Reader
		want    []record.Record
		wantErr bool
	}{
		{
			name: "read-simple",
			file: strings.NewReader(inputSimple),
			want: []record.Record{
				{
					ID:       "sequence1",
					Sequence: record.NewSequence("ATGCGAATTCAG"),
				},
				{
					ID:       "sequence2",
					Sequence: record.NewSequence("ATGGCACTGA"),
				},
				{
					ID:       "sequence3",
					Sequence: record.NewSequence("ATGCGTAGCATCAG"),
				},
			},
			wantErr: false,
		},
		{
			name: "read-multiline-sequences",
			file: strings.NewReader(inputMultiline),
			want: []record.Record{
				{
					ID:       "sequence1",
					Sequence: record.NewSequence("ATGCGAATTCAGATGGCACTGA"),
				},
				{
					ID:       "sequence2",
					Sequence: record.NewSequence("ATGGCACTGAATGCGTAGCATCAG"),
				},
				{
					ID:       "sequence3",
					Sequence: record.NewSequence("ATGCGTAGCATCAGATGCGAATTCAG"),
				},
			},
			wantErr: false,
		},
		{
			name: "MultilineWithComplicatedLabels",
			file: strings.NewReader(inputComplicated),
			want: []record.Record{
				{
					ID:       "test <trap> ab > cd",
					Sequence: record.NewSequence("UACACUGUGGAUCCGGUGAGGUAGUAGGUUGUAUAGUUUGGAAUAUUACCACCGGUGAACUAUGCAAUUUUCUACCUUACCGGAGACAGAACUCUUCGA"),
				},
				{
					ID:       "cel-lin-4 MI0000002 Caenorhabditis elegans lin-4 stem-loop",
					Sequence: record.NewSequence("AUGCUUCCGGCCUGUUCCCUGAGACCUCAAGUGUGAGUGUACUAUUGAUGCUUCACACCUGGGCUCUCCGGGUACCAGGACGGUUUGAGCAGAU"),
				},
				{
					ID:       "cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop",
					Sequence: record.NewSequence("CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGCGGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAACAAGGUUUCCGUAGGUGAACUGCGGA"),
				},
				{
					ID:       "record with no sequence",
					Sequence: record.NewSequence(""),
				},
				{
					ID:       "U51103.1.1480 Bacteria;Proteobacteria;Gammaproteobacteria;Xanthomonadales;Xanthomonadaceae;Thermomonas;denitrifying Fe<II>-oxidizing bacterium",
					Sequence: record.NewSequence("UGGCGGCAGGCCUAACACAUGCAAGUCGAACGGCAGCACAGCAGAGCUUGCUCUGUGGGUGGCGAGUGGCGGACGGGUGAGGAAUACAUGGGAAUCUGCCCAGUCGUGGGGGAUAACGUAUGGAAACGUACGCUAAUACCGCAUGCGCCCUUUGGGGGAA"),
				},
				{
					ID:       "cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop",
					Sequence: record.NewSequence("CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGCGGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAACAAGGUUUCCGUAGGUGAACUGCGGA"),
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadFASTAStream(tt.file)
			if (err != nil) != tt.wantErr {
				t.Errorf("ReadFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ReadFile() got = %v, want %v", got, tt.want)
			}
		})
	}
}

var output = `>sequence1
ATGCGAATTCAGATGGCACTGA
>sequence2
ATGGCACTGAATGCGTAGCATCAG
>sequence3
ATGCGTAGCATCAGATGCGAATTCAG
`

func Test_writeFASTA(t *testing.T) {
	tests := []struct {
		name       string
		sequences  []record.Record
		wantWriter string
		wantErr    bool
	}{
		{
			name: "simple",
			sequences: []record.Record{
				{
					ID:       "sequence1",
					Sequence: record.NewSequence("ATGCGAATTCAGATGGCACTGA"),
				},
				{
					ID:       "sequence2",
					Sequence: record.NewSequence("ATGGCACTGAATGCGTAGCATCAG"),
				},
				{
					ID:       "sequence3",
					Sequence: record.NewSequence("ATGCGTAGCATCAGATGCGAATTCAG"),
				},
			},
			wantWriter: output,
			wantErr:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := &bytes.Buffer{}
			err := writeFASTA(writer, tt.sequences)
			if (err != nil) != tt.wantErr {
				t.Errorf("writeFASTA() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if gotWriter := writer.String(); gotWriter != tt.wantWriter {
				t.Errorf("writeFASTA() gotWriter = %v, want %v", gotWriter, tt.wantWriter)
			}
		})
	}
}
