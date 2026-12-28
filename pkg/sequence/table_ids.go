package sequence

// TableID is the number of a genetic code table of NCBI. An int variable needs a
// conversion, such as TableID(n). GetCodonTable returns an error for a number
// without a table.
type TableID int

// The genetic code tables of NCBI. The name of a constant is the first NCBI name
// of the table. The NCBI numbers have gaps.
const (
	Standard                            TableID = 1
	VertebrateMitochondrial             TableID = 2
	YeastMitochondrial                  TableID = 3
	MoldMitochondrial                   TableID = 4 // also Protozoan Mitochondrial; Coelenterate Mitochondrial; Mycoplasma; Spiroplasma
	InvertebrateMitochondrial           TableID = 5
	CiliateNuclear                      TableID = 6 // also Dasycladacean Nuclear; Hexamita Nuclear
	EchinodermMitochondrial             TableID = 9 // also Flatworm Mitochondrial
	EuplotidNuclear                     TableID = 10
	BacterialArchaealPlantPlastid       TableID = 11
	AlternativeYeastNuclear             TableID = 12
	AscidianMitochondrial               TableID = 13
	AlternativeFlatwormMitochondrial    TableID = 14
	BlepharismaMacronuclear             TableID = 15
	ChlorophyceanMitochondrial          TableID = 16
	TrematodeMitochondrial              TableID = 21
	ScenedesmusObliquusMitochondrial    TableID = 22
	ThraustochytriumMitochondrial       TableID = 23
	RhabdopleuridaeMitochondrial        TableID = 24
	CandidateDivisionSR1Gracilibacteria TableID = 25
	PachysolenTannophilusNuclear        TableID = 26
	KaryorelictNuclear                  TableID = 27
	CondylostomaNuclear                 TableID = 28
	MesodiniumNuclear                   TableID = 29
	PeritrichNuclear                    TableID = 30
	BlastocrithidiaNuclear              TableID = 31
	BalanophoraceaePlastid              TableID = 32
	CephalodiscidaeMitochondrial        TableID = 33
)
