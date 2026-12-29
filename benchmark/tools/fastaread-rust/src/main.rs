//! Reads a FASTA file with one of two crates and prints the number of records
//! and bases.
//!
//! usage: fastaread-rust <needletail|seq_io> <mode> <file>
//!
//! | Mode     | Work for each record                                              |
//! | -------- | ----------------------------------------------------------------- |
//! | validate | One contiguous sequence, and a check of each base.                |
//! | sequence | One contiguous sequence.                                          |
//! | count    | Only the number of bases, without a copy of the sequence.         |
//! | hash     | One contiguous sequence, and a checksum of the header and sequence. |
//!
//! No crate validates bases by default. The check uses the alphabet and the
//! algorithm of FASTAReader in Ribosome: one table lookup for each byte.

use std::{env, error::Error, process};

use needletail::parse_fastx_file;
use seq_io::fasta::{Reader, Record};

const fn alphabet(symbols: &[u8]) -> [bool; 256] {
    let mut table = [false; 256];
    let mut i = 0;
    while i < symbols.len() {
        table[symbols[i] as usize] = true;
        table[symbols[i].to_ascii_lowercase() as usize] = true;
        i += 1;
    }
    table
}

static DNA: [bool; 256] = alphabet(b"ACGTRYSWKMBDHVN-");

#[derive(Clone, Copy, PartialEq)]
enum Mode {
    Validate,
    Sequence,
    Count,
    Hash,
}

struct Totals {
    records: u64,
    bases: u64,
    hash: u64, // FNV-1a
}

impl Totals {
    fn add(&mut self, mode: Mode, header: &[u8], sequence: &[u8]) -> Result<(), Box<dyn Error>> {
        self.records += 1;
        self.bases += sequence.len() as u64;
        if mode == Mode::Validate {
            if let Some(i) = sequence.iter().position(|&b| !DNA[b as usize]) {
                return Err(format!("record {}: invalid symbol at byte {}", self.records, i + 1).into());
            }
        }
        if mode == Mode::Hash {
            for &b in header.iter().chain(b"\n").chain(sequence).chain(b"\n") {
                self.hash = (self.hash ^ b as u64).wrapping_mul(0x100000001b3);
            }
        }
        Ok(())
    }
}

fn read(library: &str, mode: Mode, file: &str) -> Result<Totals, Box<dyn Error>> {
    let mut totals = Totals { records: 0, bases: 0, hash: 0xcbf29ce484222325 };
    match library {
        "needletail" => {
            let mut reader = parse_fastx_file(file)?;
            while let Some(record) = reader.next() {
                let record = record?;
                if mode == Mode::Count {
                    totals.records += 1;
                    totals.bases += record.num_bases() as u64;
                } else {
                    totals.add(mode, record.id(), &record.seq())?;
                }
            }
        }
        "seq_io" => {
            let mut reader = Reader::from_path(file)?;
            while let Some(record) = reader.next() {
                let record = record?;
                if mode == Mode::Count {
                    totals.records += 1;
                    totals.bases += record.seq_lines().map(|line| line.len() as u64).sum::<u64>();
                } else {
                    totals.add(mode, record.head(), &record.full_seq())?;
                }
            }
        }
        _ => return Err(format!("unknown library {library}").into()),
    }
    Ok(totals)
}

fn main() {
    let arguments: Vec<String> = env::args().skip(1).collect();
    let [library, mode, file] = arguments.as_slice() else {
        eprintln!("usage: fastaread-rust <needletail|seq_io> <validate|sequence|count|hash> <file>");
        process::exit(2);
    };
    let mode = match mode.as_str() {
        "validate" => Mode::Validate,
        "sequence" => Mode::Sequence,
        "count" => Mode::Count,
        "hash" => Mode::Hash,
        _ => {
            eprintln!("fastaread-rust: unknown mode {mode}");
            process::exit(2);
        }
    };
    match read(library, mode, file) {
        Ok(totals) if mode == Mode::Hash => println!("{:016x}", totals.hash),
        Ok(totals) => println!("{} {}", totals.records, totals.bases),
        Err(err) => {
            eprintln!("fastaread-rust: {err}");
            process::exit(1);
        }
    }
}
