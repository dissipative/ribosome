# Comparison of Ribosome with tools in other languages

Values are medians, with the minimum and the maximum in parentheses.
The time ratio is the tool divided by the first tool of the case. A ratio below 1 shows a faster tool.
Peak memory is the maximum resident set size of the process.

## Process start: one record of nine bases

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `start` | 1 frame | ribosome | 40 | 1.8 (1.7 to 2.4) | 1.00 | 1.8 | 2.5 (2.5 to 2.5) |
| `start` | 1 frame | seqkit | 40 | 20.0 (15.1 to 22.2) | 11.03 | 20.1 | 26.7 (18.1 to 29.5) |
| `start` | 1 frame | transeq | 40 | 15.5 (15.1 to 18.1) | 8.55 | 15.4 | 18.3 (18.3 to 18.3) |
| `start` | 1 frame | biopython | 40 | 158.8 (151.6 to 172.4) | 87.70 | 158.7 | 41.6 (41.6 to 41.6) |
| `start` | 1 frame | python3, empty script | 40 | 11.0 (10.6 to 12.4) | 6.09 | 10.9 | 7.9 (7.9 to 7.9) |

## FASTA to protein FASTA, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 frame | ribosome | 10 | 18.9 (18.7 to 19.5) | 1.00 | 19.1 | 2.7 (2.7 to 2.7) |
| `short-small` | 1 frame | seqkit | 10 | 82.8 (80.9 to 87.9) | 4.37 | 83.0 | 24.3 (23.2 to 34.7) |
| `short-small` | 1 frame | transeq | 10 | 110.3 (109.6 to 110.8) | 5.82 | 110.2 | 18.3 (18.3 to 18.3) |
| `short-small` | 1 frame | biopython | 10 | 745.8 (739.6 to 754.7) | 39.37 | 745.3 | 41.7 (41.7 to 41.8) |
| `short-small` | 6 frames | ribosome | 10 | 63.4 (63.0 to 63.8) | 1.00 | 63.7 | 2.7 (2.7 to 2.7) |
| `short-small` | 6 frames | seqkit | 10 | 428.6 (422.0 to 430.7) | 6.76 | 429.6 | 57.9 (47.3 to 59.4) |
| `short-small` | 6 frames | transeq | 10 | 271.1 (270.1 to 272.4) | 4.27 | 270.9 | 18.3 (18.3 to 18.3) |
| `short-small` | 6 frames | biopython | 10 | 3543.0 (3503.1 to 3551.3) | 55.87 | 3542.7 | 41.7 (41.7 to 41.8) |
| `short-small` | 6 frames | transeq -alternative | 10 | 309.5 (308.0 to 312.6) | 4.88 | 309.3 | 18.3 (18.3 to 18.3) |
| `short-small` | 6 frames | esl-translate -l 1 | 10 | 339.3 (338.2 to 340.5) | 5.35 | 339.2 | 1.6 (1.6 to 1.6) |
| `short-small` | 6 frames | esl-translate -l 20 | 10 | 180.9 (180.0 to 181.9) | 2.85 | 180.8 | 1.6 (1.6 to 1.6) |
| `short-small` | 6 frames | orfm -m 3 | 10 | 261.7 (259.9 to 262.7) | 4.13 | 261.5 | 3.1 (3.1 to 3.2) |
| `short-small` | 6 frames | orfm -m 96 | 10 | 78.4 (77.5 to 89.8) | 1.24 | 78.3 | 3.2 (3.1 to 3.2) |
| `short-large` | 1 frame | ribosome | 10 | 83.4 (82.8 to 84.4) | 1.00 | 83.7 | 2.7 (2.7 to 2.7) |
| `short-large` | 1 frame | seqkit | 10 | 340.9 (334.1 to 344.8) | 4.09 | 342.0 | 58.4 (46.2 to 61.5) |
| `short-large` | 1 frame | transeq | 10 | 485.5 (483.9 to 487.7) | 5.82 | 485.4 | 18.3 (18.3 to 18.4) |
| `short-large` | 1 frame | biopython | 10 | 3085.6 (3058.9 to 3108.8) | 37.01 | 3085.3 | 41.7 (41.7 to 41.7) |
| `short-large` | 6 frames | ribosome | 10 | 306.0 (302.0 to 310.1) | 1.00 | 306.6 | 2.7 (2.7 to 2.7) |
| `short-large` | 6 frames | seqkit | 10 | 2001.9 (1992.4 to 2004.9) | 6.54 | 2004.2 | 58.0 (52.6 to 64.3) |
| `short-large` | 6 frames | transeq | 10 | 1286.5 (1276.5 to 1300.8) | 4.20 | 1285.8 | 18.3 (18.3 to 18.3) |
| `short-large` | 6 frames | biopython | 10 | 16942.7 (16858.2 to 17016.0) | 55.36 | 16942.3 | 41.7 (41.7 to 41.8) |
| `short-large` | 6 frames | transeq -alternative | 10 | 1482.0 (1475.7 to 1492.5) | 4.84 | 1481.8 | 18.3 (18.3 to 18.3) |
| `short-large` | 6 frames | esl-translate -l 1 | 10 | 1677.8 (1666.1 to 1689.1) | 5.48 | 1677.6 | 1.6 (1.6 to 1.6) |
| `short-large` | 6 frames | esl-translate -l 20 | 10 | 896.5 (887.4 to 914.7) | 2.93 | 896.3 | 1.6 (1.6 to 1.6) |
| `short-large` | 6 frames | orfm -m 3 | 10 | 1250.2 (1241.8 to 1255.1) | 4.09 | 1250.1 | 3.3 (3.1 to 3.3) |
| `short-large` | 6 frames | orfm -m 96 | 10 | 388.8 (386.2 to 391.5) | 1.27 | 388.7 | 3.2 (3.1 to 3.2) |
| `long-small` | 1 frame | ribosome | 10 | 17.1 (16.7 to 17.7) | 1.00 | 17.2 | 10.0 (10.0 to 10.0) |
| `long-small` | 1 frame | seqkit | 10 | 73.5 (70.7 to 75.2) | 4.30 | 73.6 | 31.7 (24.0 to 32.8) |
| `long-small` | 1 frame | transeq | 10 | 45.8 (44.8 to 46.8) | 2.68 | 45.6 | 22.3 (22.3 to 22.4) |
| `long-small` | 1 frame | biopython | 10 | 646.4 (641.8 to 659.2) | 37.80 | 646.2 | 64.6 (64.6 to 64.7) |
| `long-small` | 6 frames | ribosome | 10 | 48.6 (48.2 to 49.6) | 1.00 | 48.8 | 10.0 (10.0 to 10.0) |
| `long-small` | 6 frames | seqkit | 10 | 375.0 (373.0 to 378.8) | 7.71 | 375.5 | 40.4 (37.6 to 45.9) |
| `long-small` | 6 frames | transeq | 10 | 75.3 (73.3 to 76.1) | 1.55 | 75.1 | 24.3 (24.3 to 24.3) |
| `long-small` | 6 frames | biopython | 10 | 2973.7 (2962.9 to 2995.7) | 61.14 | 2973.6 | 78.1 (78.1 to 78.2) |
| `long-small` | 6 frames | transeq -alternative | 10 | 104.6 (103.8 to 106.9) | 2.15 | 104.5 | 24.3 (24.3 to 24.4) |
| `long-small` | 6 frames | esl-translate -l 1 | 10 | 298.3 (294.9 to 300.0) | 6.13 | 298.2 | 4.6 (4.6 to 4.6) |
| `long-small` | 6 frames | esl-translate -l 20 | 10 | 177.3 (175.1 to 178.5) | 3.65 | 177.2 | 4.6 (4.6 to 4.6) |
| `long-small` | 6 frames | orfm -m 3 | 10 | 258.4 (255.2 to 266.6) | 5.31 | 258.3 | 48.1 (48.1 to 48.2) |
| `long-small` | 6 frames | orfm -m 96 | 10 | 94.6 (93.6 to 96.5) | 1.94 | 94.5 | 20.1 (20.0 to 20.1) |
| `long-large` | 1 frame | ribosome | 10 | 61.7 (61.0 to 62.0) | 1.00 | 61.9 | 10.0 (9.9 to 10.0) |
| `long-large` | 1 frame | seqkit | 10 | 290.3 (287.8 to 292.5) | 4.70 | 290.7 | 41.2 (33.7 to 43.7) |
| `long-large` | 1 frame | transeq | 10 | 151.5 (150.0 to 153.3) | 2.45 | 151.4 | 22.3 (22.3 to 22.4) |
| `long-large` | 1 frame | biopython | 10 | 2580.9 (2543.4 to 2634.2) | 41.80 | 2580.7 | 73.2 (73.2 to 73.2) |
| `long-large` | 6 frames | ribosome | 10 | 215.0 (213.0 to 216.8) | 1.00 | 215.4 | 10.0 (10.0 to 10.1) |
| `long-large` | 6 frames | seqkit | 10 | 1774.3 (1767.6 to 1778.6) | 8.25 | 1776.0 | 51.6 (48.5 to 58.9) |
| `long-large` | 6 frames | transeq | 10 | 288.3 (285.8 to 292.9) | 1.34 | 288.2 | 24.3 (24.3 to 24.3) |
| `long-large` | 6 frames | biopython | 10 | 14190.6 (14125.7 to 14353.4) | 66.01 | 14190.0 | 78.1 (78.1 to 78.2) |
| `long-large` | 6 frames | transeq -alternative | 10 | 437.0 (432.9 to 439.6) | 2.03 | 436.9 | 24.3 (24.3 to 24.4) |
| `long-large` | 6 frames | esl-translate -l 1 | 10 | 1471.8 (1464.7 to 1492.2) | 6.85 | 1471.7 | 4.6 (4.6 to 4.6) |
| `long-large` | 6 frames | esl-translate -l 20 | 10 | 874.6 (867.9 to 884.5) | 4.07 | 874.4 | 4.6 (4.6 to 4.6) |
| `long-large` | 6 frames | orfm -m 3 | 10 | 1231.0 (1212.1 to 1243.3) | 5.73 | 1230.9 | 48.3 (48.3 to 48.4) |
| `long-large` | 6 frames | orfm -m 96 | 10 | 420.3 (413.1 to 424.0) | 1.96 | 420.1 | 20.1 (20.0 to 20.2) |
| `one-record-large` | 1 frame | ribosome | 10 | 89.4 (84.0 to 93.2) | 1.00 | 89.6 | 64.8 (64.8 to 64.8) |
| `one-record-large` | 1 frame | seqkit | 10 | 315.9 (313.3 to 319.5) | 3.53 | 316.2 | 101.8 (99.8 to 102.8) |
| `one-record-large` | 1 frame | transeq | 10 | 173.4 (171.6 to 176.2) | 1.94 | 173.3 | 68.8 (68.8 to 68.8) |
| `one-record-large` | 1 frame | biopython | 10 | 2644.7 (2625.3 to 2665.5) | 29.58 | 2644.5 | 252.8 (252.8 to 252.8) |
| `one-record-large` | 6 frames | ribosome | 10 | 242.6 (237.5 to 244.6) | 1.00 | 243.0 | 64.8 (64.7 to 64.8) |
| `one-record-large` | 6 frames | seqkit | 10 | 1805.6 (1793.3 to 1811.7) | 7.44 | 1807.3 | 142.7 (140.5 to 143.2) |
| `one-record-large` | 6 frames | transeq | 10 | 326.8 (313.8 to 331.6) | 1.35 | 326.6 | 98.7 (98.7 to 98.7) |
| `one-record-large` | 6 frames | biopython | 10 | 14407.9 (14271.4 to 14596.7) | 59.40 | 14406.6 | 368.1 (368.1 to 368.1) |
| `one-record-large` | 6 frames | transeq -alternative | 10 | 474.6 (466.7 to 479.2) | 1.96 | 474.4 | 98.7 (98.7 to 98.8) |
| `one-record-large` | 6 frames | esl-translate -l 1 | 10 | 1505.8 (1499.8 to 1518.0) | 6.21 | 1505.6 | 31.6 (31.6 to 31.6) |
| `one-record-large` | 6 frames | esl-translate -l 20 | 10 | 899.4 (893.4 to 907.1) | 3.71 | 899.1 | 31.6 (31.6 to 31.6) |
| `one-record-large` | 6 frames | orfm -m 3 | 10 | 1238.8 (1228.9 to 1254.5) | 5.11 | 1238.7 | 417.3 (417.3 to 417.4) |
| `one-record-large` | 6 frames | orfm -m 96 | 10 | 438.3 (423.9 to 447.0) | 1.81 | 438.1 | 164.7 (164.6 to 164.7) |
| `very-short` | 1 frame | ribosome | 10 | 88.3 (87.9 to 89.1) | 1.00 | 88.4 | 2.7 (2.7 to 2.7) |
| `very-short` | 1 frame | seqkit | 10 | 193.4 (190.2 to 203.8) | 2.19 | 193.8 | 57.6 (47.8 to 66.4) |
| `very-short` | 1 frame | transeq | 10 | 1012.9 (1008.0 to 1019.5) | 11.48 | 1012.7 | 18.3 (18.3 to 18.3) |
| `very-short` | 1 frame | biopython | 10 | 2573.4 (2560.0 to 2610.3) | 29.16 | 2572.9 | 41.6 (41.6 to 41.6) |
| `very-short` | 6 frames | ribosome | 10 | 317.8 (313.6 to 319.2) | 1.00 | 318.7 | 2.7 (2.7 to 2.7) |
| `very-short` | 6 frames | seqkit | 10 | 954.2 (941.2 to 961.1) | 3.00 | 955.6 | 66.0 (55.0 to 67.3) |
| `very-short` | 6 frames | transeq | 10 | 2968.9 (2933.2 to 2981.1) | 9.34 | 2968.6 | 18.3 (18.3 to 18.3) |
| `very-short` | 6 frames | biopython | 10 | 13656.3 (13576.4 to 13771.7) | 42.98 | 13655.6 | 41.6 (41.6 to 41.6) |
| `very-short` | 6 frames | transeq -alternative | 10 | 2913.7 (2909.1 to 2936.9) | 9.17 | 2913.4 | 18.3 (18.3 to 18.3) |
| `very-short` | 6 frames | esl-translate -l 1 | 10 | 925.7 (919.6 to 937.8) | 2.91 | 925.5 | 1.6 (1.5 to 1.6) |
| `very-short` | 6 frames | orfm -m 3 | 10 | 754.2 (750.4 to 757.6) | 2.37 | 754.0 | 3.2 (3.1 to 3.2) |
| `only-n` | 1 frame | ribosome | 10 | 27.6 (27.2 to 28.0) | 1.00 | 27.8 | 9.9 (9.9 to 10.0) |
| `only-n` | 1 frame | seqkit | 10 | 42.4 (40.3 to 45.2) | 1.54 | 42.5 | 28.7 (23.2 to 33.2) |
| `only-n` | 1 frame | transeq | 10 | 45.9 (45.3 to 46.2) | 1.66 | 45.8 | 22.3 (22.3 to 22.4) |
| `only-n` | 1 frame | biopython | 10 | 1600.7 (1582.3 to 1613.1) | 58.00 | 1600.5 | 64.7 (64.6 to 64.7) |
| `only-n` | 6 frames | ribosome | 10 | 112.8 (111.8 to 117.6) | 1.00 | 113.0 | 10.0 (9.9 to 10.1) |
| `only-n` | 6 frames | seqkit | 10 | 190.8 (187.0 to 192.3) | 1.69 | 191.1 | 45.8 (40.3 to 47.8) |
| `only-n` | 6 frames | transeq | 10 | 74.8 (73.4 to 75.6) | 0.66 | 74.7 | 24.3 (24.3 to 24.3) |
| `only-n` | 6 frames | biopython | 10 | 8688.2 (8571.6 to 8733.1) | 77.04 | 8687.9 | 77.2 (77.1 to 77.2) |
| `only-n` | 6 frames | transeq -alternative | 10 | 104.1 (102.9 to 107.0) | 0.92 | 104.0 | 24.3 (24.3 to 24.3) |
| `only-n` | 6 frames | orfm -m 3 | 10 | 48.4 (47.5 to 50.9) | 0.43 | 48.3 | 16.8 (16.7 to 16.8) |
| `only-n` | 6 frames | orfm -m 96 | 10 | 48.5 (48.1 to 50.1) | 0.43 | 48.4 | 16.8 (16.7 to 16.8) |

## Reverse complement of FASTA, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | reverse complement | ribosome | 10 | 26.0 (24.9 to 26.7) | 1.00 | 26.1 | 7.2 (7.1 to 7.6) |
| `short-small` | reverse complement | seqkit | 10 | 75.4 (73.0 to 80.6) | 2.90 | 75.6 | 73.5 (72.2 to 73.7) |
| `short-small` | reverse complement | revseq | 10 | 117.1 (116.6 to 117.5) | 4.51 | 117.0 | 18.3 (18.3 to 18.3) |
| `short-small` | reverse complement | biopython | 10 | 224.4 (217.9 to 230.4) | 8.63 | 224.2 | 41.6 (41.6 to 41.6) |
| `short-large` | reverse complement | ribosome | 10 | 109.9 (107.7 to 119.6) | 1.00 | 110.1 | 7.3 (6.9 to 7.7) |
| `short-large` | reverse complement | seqkit | 10 | 189.6 (188.8 to 196.5) | 1.73 | 190.3 | 73.4 (72.5 to 73.7) |
| `short-large` | reverse complement | revseq | 10 | 520.9 (519.4 to 524.3) | 4.74 | 520.8 | 18.3 (18.3 to 18.3) |
| `short-large` | reverse complement | biopython | 10 | 501.6 (495.7 to 506.8) | 4.57 | 501.4 | 41.7 (41.7 to 41.8) |
| `long-small` | reverse complement | ribosome | 10 | 24.7 (23.8 to 26.1) | 1.00 | 24.8 | 18.6 (18.5 to 18.6) |
| `long-small` | reverse complement | seqkit | 10 | 77.1 (73.5 to 85.5) | 3.12 | 77.2 | 79.2 (78.4 to 79.9) |
| `long-small` | reverse complement | revseq | 10 | 70.0 (69.6 to 70.9) | 2.83 | 69.9 | 19.5 (19.5 to 19.5) |
| `long-small` | reverse complement | biopython | 10 | 217.3 (213.9 to 226.1) | 8.80 | 217.1 | 69.0 (69.0 to 69.0) |
| `long-large` | reverse complement | ribosome | 10 | 76.6 (75.7 to 79.5) | 1.00 | 76.8 | 18.6 (18.5 to 18.8) |
| `long-large` | reverse complement | seqkit | 10 | 187.9 (182.0 to 189.1) | 2.45 | 188.5 | 79.4 (78.4 to 79.9) |
| `long-large` | reverse complement | revseq | 10 | 277.4 (275.4 to 279.3) | 3.62 | 277.2 | 19.5 (19.4 to 19.5) |
| `long-large` | reverse complement | biopython | 10 | 422.8 (417.1 to 433.2) | 5.52 | 422.7 | 71.6 (71.6 to 71.6) |
| `one-record-large` | reverse complement | ribosome | 10 | 119.4 (114.0 to 130.6) | 1.00 | 119.8 | 124.4 (124.3 to 154.1) |
| `one-record-large` | reverse complement | seqkit | 10 | 230.1 (224.7 to 239.5) | 1.93 | 231.0 | 177.6 (176.7 to 178.0) |
| `one-record-large` | reverse complement | revseq | 10 | 290.1 (284.2 to 292.4) | 2.43 | 289.9 | 48.8 (48.8 to 48.9) |
| `one-record-large` | reverse complement | biopython | 10 | 474.7 (462.2 to 491.9) | 3.97 | 474.5 | 309.6 (309.6 to 309.8) |
| `very-short` | reverse complement | ribosome | 10 | 69.2 (68.8 to 72.7) | 1.00 | 69.6 | 7.0 (6.7 to 7.1) |
| `very-short` | reverse complement | seqkit | 10 | 109.2 (106.1 to 120.7) | 1.58 | 109.6 | 73.4 (72.3 to 73.7) |
| `very-short` | reverse complement | revseq | 10 | 766.7 (763.9 to 768.9) | 11.08 | 766.6 | 18.3 (18.3 to 18.3) |
| `very-short` | reverse complement | biopython | 10 | 650.8 (648.1 to 665.8) | 9.41 | 650.6 | 41.6 (41.6 to 41.6) |
| `only-n` | reverse complement | ribosome | 10 | 24.6 (23.4 to 25.7) | 1.00 | 24.8 | 18.6 (18.5 to 18.7) |
| `only-n` | reverse complement | seqkit | 10 | 76.0 (74.9 to 83.2) | 3.09 | 76.2 | 78.8 (78.5 to 79.9) |
| `only-n` | reverse complement | revseq | 10 | 69.7 (69.3 to 70.4) | 2.83 | 69.5 | 19.5 (19.5 to 19.5) |
| `only-n` | reverse complement | biopython | 10 | 212.8 (207.7 to 221.6) | 8.65 | 212.7 | 68.5 (68.5 to 68.5) |

## FASTA read, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | with validation | ribosome | 40 | 8.2 (7.8 to 8.8) | 1.00 | 8.3 | 2.0 (1.8 to 2.0) |
| `short-small` | with validation | needletail | 40 | 8.0 (7.7 to 9.7) | 0.98 | 7.9 | 1.8 (1.7 to 1.8) |
| `short-small` | with validation | seq_io | 40 | 8.4 (8.1 to 9.4) | 1.02 | 8.3 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | ribosome | 40 | 6.8 (6.2 to 7.7) | 1.00 | 6.9 | 2.0 (1.7 to 2.0) |
| `short-small` | without validation | needletail | 40 | 5.8 (5.3 to 6.9) | 0.86 | 5.7 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | seq_io | 40 | 6.1 (5.6 to 7.0) | 0.90 | 6.0 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | needletail, no copy | 40 | 4.6 (4.2 to 6.2) | 0.67 | 4.5 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | seq_io, no copy | 40 | 4.2 (3.8 to 5.0) | 0.61 | 4.1 | 1.7 (1.7 to 1.8) |
| `short-large` | with validation | ribosome | 40 | 31.5 (30.9 to 32.3) | 1.00 | 31.6 | 2.0 (1.8 to 2.0) |
| `short-large` | with validation | needletail | 40 | 32.9 (32.7 to 33.7) | 1.05 | 32.8 | 1.8 (1.7 to 1.8) |
| `short-large` | with validation | seq_io | 40 | 34.8 (34.5 to 37.3) | 1.11 | 34.6 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | ribosome | 40 | 24.2 (23.9 to 24.9) | 1.00 | 24.3 | 2.0 (1.8 to 2.0) |
| `short-large` | without validation | needletail | 40 | 21.9 (21.7 to 23.1) | 0.91 | 21.8 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | seq_io | 40 | 23.5 (23.2 to 26.6) | 0.97 | 23.4 | 1.7 (1.7 to 1.8) |
| `short-large` | without validation | needletail, no copy | 40 | 16.4 (16.1 to 18.0) | 0.68 | 16.3 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | seq_io, no copy | 40 | 14.4 (14.0 to 15.5) | 0.60 | 14.3 | 1.8 (1.7 to 1.8) |
| `long-small` | with validation | ribosome | 40 | 11.3 (10.8 to 12.3) | 1.00 | 11.4 | 9.2 (9.0 to 9.2) |
| `long-small` | with validation | needletail | 40 | 10.4 (10.0 to 11.8) | 0.92 | 10.3 | 9.2 (9.2 to 9.3) |
| `long-small` | with validation | seq_io | 40 | 9.6 (9.0 to 10.1) | 0.85 | 9.5 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | ribosome | 40 | 9.7 (9.2 to 11.8) | 1.00 | 9.8 | 9.2 (8.9 to 9.2) |
| `long-small` | without validation | needletail | 40 | 8.3 (7.6 to 10.5) | 0.86 | 8.2 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | seq_io | 40 | 7.5 (6.7 to 10.6) | 0.77 | 7.4 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | needletail, no copy | 40 | 5.2 (4.7 to 8.5) | 0.54 | 5.1 | 6.2 (6.2 to 6.3) |
| `long-small` | without validation | seq_io, no copy | 40 | 4.9 (4.4 to 7.2) | 0.50 | 4.8 | 6.2 (6.2 to 6.3) |
| `long-large` | with validation | ribosome | 40 | 31.4 (30.4 to 32.0) | 1.00 | 31.5 | 9.2 (9.1 to 9.3) |
| `long-large` | with validation | needletail | 40 | 29.9 (29.3 to 30.5) | 0.95 | 29.8 | 9.2 (9.2 to 9.3) |
| `long-large` | with validation | seq_io | 40 | 25.9 (24.8 to 27.9) | 0.82 | 25.8 | 9.2 (9.2 to 9.3) |
| `long-large` | without validation | ribosome | 40 | 24.4 (23.0 to 25.8) | 1.00 | 24.5 | 9.2 (9.0 to 9.2) |
| `long-large` | without validation | needletail | 40 | 19.4 (18.8 to 22.4) | 0.79 | 19.2 | 9.2 (9.2 to 9.3) |
| `long-large` | without validation | seq_io | 40 | 15.3 (14.5 to 15.9) | 0.63 | 15.2 | 9.2 (9.2 to 9.3) |
| `long-large` | without validation | needletail, no copy | 40 | 12.8 (12.4 to 13.5) | 0.52 | 12.7 | 6.2 (6.2 to 6.3) |
| `long-large` | without validation | seq_io, no copy | 40 | 11.8 (11.4 to 12.6) | 0.48 | 11.7 | 6.2 (6.2 to 6.3) |
| `one-record-large` | with validation | ribosome | 40 | 54.2 (50.5 to 59.1) | 1.00 | 54.4 | 64.1 (63.8 to 64.1) |
| `one-record-large` | with validation | needletail | 40 | 52.2 (48.2 to 54.5) | 0.96 | 52.0 | 69.3 (69.2 to 69.3) |
| `one-record-large` | with validation | seq_io | 40 | 48.3 (44.3 to 52.4) | 0.89 | 48.2 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | ribosome | 40 | 46.9 (44.0 to 49.7) | 1.00 | 47.1 | 64.0 (63.8 to 64.1) |
| `one-record-large` | without validation | needletail | 40 | 40.6 (38.4 to 43.8) | 0.87 | 40.5 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | seq_io | 40 | 36.4 (34.5 to 40.1) | 0.78 | 36.3 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | needletail, no copy | 40 | 25.5 (23.3 to 27.2) | 0.54 | 25.3 | 39.3 (39.2 to 39.3) |
| `one-record-large` | without validation | seq_io, no copy | 40 | 24.4 (22.6 to 26.7) | 0.52 | 24.3 | 39.3 (39.2 to 39.3) |
| `very-short` | with validation | ribosome | 40 | 21.7 (21.3 to 23.4) | 1.00 | 21.9 | 2.0 (1.8 to 2.0) |
| `very-short` | with validation | needletail | 40 | 17.4 (17.1 to 19.0) | 0.80 | 17.3 | 1.8 (1.7 to 1.8) |
| `very-short` | with validation | seq_io | 40 | 14.8 (14.6 to 15.4) | 0.68 | 14.7 | 1.8 (1.7 to 1.8) |
| `very-short` | without validation | ribosome | 40 | 20.8 (20.6 to 23.5) | 1.00 | 20.9 | 2.0 (1.7 to 2.0) |
| `very-short` | without validation | needletail | 40 | 14.1 (13.8 to 14.5) | 0.68 | 13.9 | 1.8 (1.7 to 1.8) |
| `very-short` | without validation | seq_io | 40 | 11.3 (11.0 to 11.7) | 0.54 | 11.2 | 1.7 (1.7 to 1.8) |
| `very-short` | without validation | needletail, no copy | 40 | 13.9 (13.6 to 16.4) | 0.67 | 13.8 | 1.8 (1.7 to 1.8) |
| `very-short` | without validation | seq_io, no copy | 40 | 10.8 (10.5 to 11.2) | 0.52 | 10.7 | 1.8 (1.7 to 1.8) |
| `only-n` | with validation | ribosome | 40 | 11.2 (10.7 to 13.3) | 1.00 | 11.3 | 9.2 (9.0 to 9.2) |
| `only-n` | with validation | needletail | 40 | 10.2 (9.4 to 10.5) | 0.91 | 10.1 | 9.2 (9.2 to 9.3) |
| `only-n` | with validation | seq_io | 40 | 9.4 (8.5 to 10.0) | 0.84 | 9.3 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | ribosome | 40 | 9.7 (9.1 to 11.1) | 1.00 | 9.8 | 9.2 (8.9 to 9.2) |
| `only-n` | without validation | needletail | 40 | 8.0 (7.3 to 8.7) | 0.83 | 7.9 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | seq_io | 40 | 7.3 (6.5 to 7.9) | 0.76 | 7.2 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | needletail, no copy | 40 | 5.0 (4.5 to 5.5) | 0.52 | 4.9 | 6.2 (6.2 to 6.3) |
| `only-n` | without validation | seq_io, no copy | 40 | 4.7 (4.3 to 5.3) | 0.49 | 4.6 | 6.2 (6.2 to 6.3) |

## FASTA to protein FASTA, SeqKit with 4 threads and Ribosome without a limit

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-large` | 1 frame | ribosome | 10 | 84.0 (83.3 to 84.8) | 1.00 | 84.4 | 2.8 (2.7 to 2.8) |
| `short-large` | 1 frame | seqkit | 10 | 334.5 (331.2 to 339.2) | 3.98 | 345.6 | 49.0 (47.8 to 60.2) |
| `short-large` | 6 frames | ribosome | 10 | 307.2 (306.3 to 308.9) | 1.00 | 308.4 | 2.8 (2.7 to 2.8) |
| `short-large` | 6 frames | seqkit | 10 | 2002.5 (1996.9 to 2009.6) | 6.52 | 2034.6 | 50.6 (49.7 to 60.7) |
| `long-large` | 1 frame | ribosome | 10 | 61.1 (60.2 to 61.5) | 1.00 | 62.9 | 10.3 (10.1 to 10.9) |
| `long-large` | 1 frame | seqkit | 10 | 290.2 (286.3 to 293.5) | 4.75 | 297.3 | 39.2 (31.9 to 47.4) |
| `long-large` | 6 frames | ribosome | 10 | 217.0 (215.5 to 218.9) | 1.00 | 219.1 | 10.3 (10.1 to 11.2) |
| `long-large` | 6 frames | seqkit | 10 | 1782.3 (1778.2 to 1787.1) | 8.21 | 1795.1 | 58.0 (49.0 to 63.2) |

## ORF search in the forward strand, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | minimum of 30 bases | ribosome | 10 | 172.9 (162.1 to 177.3) | 1.00 | 173.1 | 39.6 (39.4 to 40.8) |
| `short-small` | minimum of 30 bases | orfipy | 10 | 698.7 (695.5 to 714.4) | 4.04 | 698.8 | 17.6 (17.6 to 17.6) |
| `short-large` | minimum of 30 bases | ribosome | 10 | 837.1 (790.3 to 851.7) | 1.00 | 838.9 | 174.0 (172.0 to 183.9) |
| `short-large` | minimum of 30 bases | orfipy | 10 | 3241.3 (3217.1 to 3245.8) | 3.87 | 3241.3 | 17.6 (17.6 to 17.6) |
| `long-small` | minimum of 30 bases | ribosome | 10 | 131.9 (130.1 to 141.3) | 1.00 | 132.3 | 39.4 (35.1 to 39.8) |
| `long-small` | minimum of 30 bases | orfipy | 10 | 732.1 (726.5 to 734.3) | 5.55 | 732.2 | 80.0 (80.0 to 80.1) |
| `long-large` | minimum of 30 bases | ribosome | 10 | 623.2 (607.8 to 629.8) | 1.00 | 625.2 | 159.9 (153.8 to 161.1) |
| `long-large` | minimum of 30 bases | orfipy | 10 | 3317.6 (3310.8 to 3408.1) | 5.32 | 3317.6 | 92.8 (92.8 to 92.9) |
| `one-record-large` | minimum of 30 bases | ribosome | 10 | 685.1 (663.5 to 707.2) | 1.00 | 686.1 | 264.6 (226.8 to 268.1) |
| `one-record-large` | minimum of 30 bases | orfipy | 10 | 3568.9 (3544.0 to 3624.0) | 5.21 | 3567.8 | 498.5 (498.4 to 500.5) |
| `very-short` | minimum of 3 bases | ribosome | 10 | 405.2 (388.3 to 424.1) | 1.00 | 405.6 | 151.8 (124.8 to 182.6) |
| `very-short` | minimum of 3 bases | orfipy | 10 | 2139.9 (2126.4 to 2156.0) | 5.28 | 2139.8 | 17.5 (17.4 to 17.5) |

## ORF search in the forward strand, without a limit for threads and processes

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-large` | minimum of 30 bases | ribosome | 10 | 475.9 (472.4 to 480.1) | 1.00 | 874.1 | 184.0 (183.7 to 184.3) |
| `short-large` | minimum of 30 bases | orfipy | 10 | 1519.4 (1471.1 to 1545.9) | 3.19 | 4370.5 | 81.7 (81.6 to 81.9) |
| `long-large` | minimum of 30 bases | ribosome | 10 | 412.2 (408.1 to 419.7) | 1.00 | 637.3 | 167.9 (161.7 to 176.8) |
| `long-large` | minimum of 30 bases | orfipy | 10 | 3627.1 (3564.0 to 3692.8) | 8.80 | 3701.1 | 266.1 (266.1 to 266.2) |
