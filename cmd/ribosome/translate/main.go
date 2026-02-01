package translate

import (
	"bufio"
	"fmt"
	"github.com/dissipative/ribosome/pkg/bioio"
	"github.com/jessevdk/go-flags"
	"os"
)

/**
Flags:
  -x, --allow-unknown-codon                     translate unknown code to 'X'. And you may not use flag
                                                --trim which removes 'X'
  -F, --append-frame                            append frame information to sequence ID
      --clean                                   change all STOP codon positions from the '*' character
                                                to 'X' (an unknown residue)
  -f, --frame strings                           frame(s) to translate, available value: 1, 2, 3, -1, -2,
                                                -3, and 6 for all six frames (default [1])
  -h, --help                                    help for translate
  -M, --init-codon-as-M                         translate initial codon at beginning to 'M'
  -l, --list-transl-table int                   show details of translate table N, 0 for all (default -1)
  -L, --list-transl-table-with-amb-codons int   show details of translate table N (including ambigugous
                                                codons), 0 for all.  (default -1)
  -T, --transl-table int                        translate table/genetic code, type 'seqkit translate
                                                --help' for more details (default 1)
      --trim                                    remove all 'X' and '*' characters from the right end of
                                                the translation
*/

type Options struct {
	AllowUnknownCodon            bool  `short:"x" long:"allow-unknown-codon" description:"translate unknown code to 'X'. And you may not use flag --trim which removes 'X'"`
	AppendFrame                  bool  `short:"F" long:"append-frame" description:"append frame information to sequence ID"`
	Clean                        bool  `long:"clean" description:"change all STOP codon positions from the '*' character to 'X' (an unknown residue)"`
	Frame                        []int `short:"f" long:"frame" description:"frame(s) to translate, available value: 1, 2, 3, -1, -2, -3, and 6 for all six frames" default:"1"`
	InitCodonAsM                 bool  `short:"M" long:"init-codon-as-M" description:"translate initial codon at beginning to 'M'"`
	ListTranslTable              int   `short:"l" long:"list-transl-table" description:"show details of translate table N, 0 for all" default:"-1"`
	ListTranslTableWithAmbCodons int   `short:"L" long:"list-transl-table-with-amb-codons" description:"show details of translate table N (including ambigugous codons), 0 for all." default:"-1"`
	TranslTable                  int   `short:"T" long:"transl-table" description:"translate table/genetic code, type 'seqkit translate --help' for more details" default:"1"`
	Trim                         bool  `long:"trim" description:"remove all 'X' and '*' characters from the right end of the translation"`
}

func Run(filename string) {
	var opts Options

	parser := flags.NewParser(&opts, flags.Default)
	parser.Name = "ribosome translate"
	parser.Usage = "[OPTIONS]"

	_, err := parser.ParseArgs(os.Args[2:])
	if err != nil {
		if flagsErr, ok := err.(*flags.Error); ok && flagsErr.Type == flags.ErrHelp {
			os.Exit(0)
		} else {
			fmt.Println("Error occurred: ", err)
			parser.WriteHelp(bufio.NewWriter(os.Stdout))
			os.Exit(1)
		}
	}

	records, err := bioio.ReadFile(filename, bioio.Fasta)
	if err != nil {
		parser.WriteHelp(bufio.NewWriter(os.Stdout))
		os.Exit(0)
	}

	// TODO: implement translation logic
	_ = records
}
