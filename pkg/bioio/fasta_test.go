package bioio

import (
	"bytes"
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
		want    []Record
		wantErr bool
	}{
		{
			name: "read-simple",
			file: strings.NewReader(inputSimple),
			want: []Record{
				{
					ID:       "sequence1",
					Sequence: "ATGCGAATTCAG",
				},
				{
					ID:       "sequence2",
					Sequence: "ATGGCACTGA",
				},
				{
					ID:       "sequence3",
					Sequence: "ATGCGTAGCATCAG",
				},
			},
			wantErr: false,
		},
		{
			name: "read-multiline-sequences",
			file: strings.NewReader(inputMultiline),
			want: []Record{
				{
					ID:       "sequence1",
					Sequence: "ATGCGAATTCAGATGGCACTGA",
				},
				{
					ID:       "sequence2",
					Sequence: "ATGGCACTGAATGCGTAGCATCAG",
				},
				{
					ID:       "sequence3",
					Sequence: "ATGCGTAGCATCAGATGCGAATTCAG",
				},
			},
			wantErr: false,
		},
		{
			name: "MultilineWithComplicatedLabels",
			file: strings.NewReader(inputComplicated),
			want: []Record{
				{
					ID:       "test <trap> ab > cd",
					Sequence: "UACACUGUGGAUCCGGUGAGGUAGUAGGUUGUAUAGUUUGGAAUAUUACCACCGGUGAACUAUGCAAUUUUCUACCUUACCGGAGACAGAACUCUUCGA",
				},
				{
					ID:       "cel-lin-4 MI0000002 Caenorhabditis elegans lin-4 stem-loop",
					Sequence: "AUGCUUCCGGCCUGUUCCCUGAGACCUCAAGUGUGAGUGUACUAUUGAUGCUUCACACCUGGGCUCUCCGGGUACCAGGACGGUUUGAGCAGAU",
				},
				{
					ID:       "cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop",
					Sequence: "CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGCGGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAACAAGGUUUCCGUAGGUGAACUGCGGA",
				},
				{
					ID:       "record with no sequence",
					Sequence: "",
				},
				{
					ID:       "U51103.1.1480 Bacteria;Proteobacteria;Gammaproteobacteria;Xanthomonadales;Xanthomonadaceae;Thermomonas;denitrifying Fe<II>-oxidizing bacterium",
					Sequence: "UGGCGGCAGGCCUAACACAUGCAAGUCGAACGGCAGCACAGCAGAGCUUGCUCUGUGGGUGGCGAGUGGCGGACGGGUGAGGAAUACAUGGGAAUCUGCCCAGUCGUGGGGGAUAACGUAUGGAAACGUACGCUAAUACCGCAUGCGCCCUUUGGGGGAA",
				},
				{
					ID:       "cel-mir-46 MI0000017 Caenorhabditis elegans miR-46 stem-loop",
					Sequence: "CUGAGGUGAAGCUGAAGAGAGCCGUCUAUUGACAGUUCAAGACCACGAGUCGUUGUGUGCGGUAUCAGGAAGUGGGCAACCGCCUCCAGACGCCGAGAAGCUGGUCAAACUUGGUCAUUUAGAGGAAGUAAAAGUCGUAACAAGGUUUCCGUAGGUGAACUGCGGA",
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := readFASTA(tt.file)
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
		sequences  []Record
		wantWriter string
		wantErr    bool
	}{
		{
			name: "simple",
			sequences: []Record{
				{
					ID:       "sequence1",
					Sequence: "ATGCGAATTCAGATGGCACTGA",
				},
				{
					ID:       "sequence2",
					Sequence: "ATGGCACTGAATGCGTAGCATCAG",
				},
				{
					ID:       "sequence3",
					Sequence: "ATGCGTAGCATCAGATGCGAATTCAG",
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
