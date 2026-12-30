# Comparison of Ribosome with tools in other languages

Values are medians, with the minimum and the maximum in parentheses.
The time ratio is the tool divided by the first tool of the case. A ratio below 1 shows a faster tool.
Peak memory is the maximum resident set size of the process.

## Process start: one record of nine bases

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `start` | 1 frame | ribosome | 40 | 1.8 (1.7 to 5.0) | 1.00 | 1.8 | 2.7 (2.6 to 2.7) |
| `start` | 1 frame | seqkit | 40 | 19.8 (15.4 to 24.5) | 10.82 | 19.9 | 26.7 (18.1 to 29.4) |
| `start` | 1 frame | transeq | 40 | 15.2 (14.7 to 16.1) | 8.30 | 15.1 | 18.3 (18.3 to 18.3) |
| `start` | 1 frame | biopython | 40 | 153.6 (147.7 to 157.5) | 83.88 | 153.5 | 41.6 (41.6 to 41.6) |
| `start` | 1 frame | python3, empty script | 40 | 10.9 (10.5 to 12.4) | 5.95 | 10.8 | 7.9 (7.9 to 7.9) |

## FASTA to protein FASTA, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 frame | ribosome | 10 | 18.7 (18.6 to 19.1) | 1.00 | 18.9 | 2.8 (2.8 to 2.8) |
| `short-small` | 1 frame | seqkit | 10 | 85.8 (80.7 to 88.0) | 4.58 | 86.0 | 34.0 (23.8 to 34.7) |
| `short-small` | 1 frame | transeq | 10 | 110.0 (109.2 to 110.6) | 5.87 | 109.8 | 18.3 (18.3 to 18.3) |
| `short-small` | 1 frame | biopython | 10 | 741.0 (739.4 to 749.6) | 39.57 | 740.8 | 41.7 (41.7 to 41.8) |
| `short-small` | 6 frames | ribosome | 10 | 64.0 (63.7 to 65.0) | 1.00 | 64.2 | 2.8 (2.8 to 2.8) |
| `short-small` | 6 frames | seqkit | 10 | 424.5 (417.9 to 428.9) | 6.64 | 425.3 | 53.4 (45.4 to 59.4) |
| `short-small` | 6 frames | transeq | 10 | 269.7 (268.4 to 272.3) | 4.22 | 269.6 | 18.3 (18.3 to 18.3) |
| `short-small` | 6 frames | biopython | 10 | 3549.4 (3532.8 to 3568.7) | 55.49 | 3549.1 | 41.7 (41.7 to 41.8) |
| `short-small` | 6 frames | transeq -alternative | 10 | 307.6 (306.4 to 311.1) | 4.81 | 307.5 | 18.3 (18.3 to 18.3) |
| `short-small` | 6 frames | esl-translate -l 1 | 10 | 339.0 (337.8 to 344.7) | 5.30 | 338.8 | 1.6 (1.6 to 1.6) |
| `short-small` | 6 frames | esl-translate -l 20 | 10 | 180.7 (179.7 to 181.2) | 2.82 | 180.6 | 1.6 (1.5 to 1.6) |
| `short-small` | 6 frames | orfm -m 3 | 10 | 261.4 (260.3 to 262.8) | 4.09 | 261.3 | 3.1 (3.1 to 3.2) |
| `short-small` | 6 frames | orfm -m 96 | 10 | 78.2 (77.6 to 78.5) | 1.22 | 78.1 | 3.1 (3.1 to 3.2) |
| `short-large` | 1 frame | ribosome | 10 | 83.9 (83.5 to 86.6) | 1.00 | 84.2 | 2.8 (2.8 to 2.8) |
| `short-large` | 1 frame | seqkit | 10 | 340.8 (336.6 to 344.8) | 4.06 | 341.3 | 58.7 (49.0 to 61.0) |
| `short-large` | 1 frame | transeq | 10 | 485.2 (483.8 to 486.1) | 5.79 | 485.1 | 18.3 (18.3 to 18.3) |
| `short-large` | 1 frame | biopython | 10 | 3092.2 (3069.1 to 3100.8) | 36.88 | 3092.0 | 41.7 (41.7 to 41.7) |
| `short-large` | 6 frames | ribosome | 10 | 310.8 (306.1 to 312.4) | 1.00 | 311.2 | 2.8 (2.8 to 2.8) |
| `short-large` | 6 frames | seqkit | 10 | 2000.2 (1989.1 to 2013.8) | 6.44 | 2002.8 | 56.9 (52.3 to 63.1) |
| `short-large` | 6 frames | transeq | 10 | 1280.5 (1275.9 to 1294.0) | 4.12 | 1280.4 | 18.3 (18.3 to 18.3) |
| `short-large` | 6 frames | biopython | 10 | 17024.8 (16908.5 to 17168.5) | 54.79 | 17024.2 | 41.7 (41.7 to 41.8) |
| `short-large` | 6 frames | transeq -alternative | 10 | 1474.8 (1471.1 to 1482.3) | 4.75 | 1474.6 | 18.3 (18.3 to 18.3) |
| `short-large` | 6 frames | esl-translate -l 1 | 10 | 1679.4 (1673.5 to 1691.9) | 5.40 | 1679.2 | 1.6 (1.5 to 1.6) |
| `short-large` | 6 frames | esl-translate -l 20 | 10 | 897.9 (893.7 to 909.5) | 2.89 | 897.8 | 1.6 (1.6 to 1.6) |
| `short-large` | 6 frames | orfm -m 3 | 10 | 1250.6 (1243.6 to 1256.3) | 4.02 | 1250.4 | 3.2 (3.1 to 3.3) |
| `short-large` | 6 frames | orfm -m 96 | 10 | 388.1 (385.9 to 391.4) | 1.25 | 388.0 | 3.1 (3.1 to 3.2) |
| `long-small` | 1 frame | ribosome | 10 | 17.7 (17.2 to 18.0) | 1.00 | 17.9 | 10.3 (10.2 to 10.3) |
| `long-small` | 1 frame | seqkit | 10 | 72.2 (71.0 to 74.9) | 4.08 | 72.6 | 26.1 (23.4 to 33.5) |
| `long-small` | 1 frame | transeq | 10 | 45.7 (45.2 to 46.1) | 2.58 | 45.6 | 22.4 (22.3 to 22.4) |
| `long-small` | 1 frame | biopython | 10 | 647.9 (643.4 to 656.6) | 36.55 | 647.7 | 64.7 (64.6 to 64.7) |
| `long-small` | 6 frames | ribosome | 10 | 48.7 (48.3 to 49.0) | 1.00 | 48.8 | 10.4 (10.2 to 10.4) |
| `long-small` | 6 frames | seqkit | 10 | 374.7 (373.2 to 377.8) | 7.69 | 375.1 | 40.4 (39.4 to 47.6) |
| `long-small` | 6 frames | transeq | 10 | 74.1 (73.2 to 75.4) | 1.52 | 74.0 | 24.3 (24.3 to 24.3) |
| `long-small` | 6 frames | biopython | 10 | 2967.5 (2945.0 to 2991.0) | 60.94 | 2967.3 | 78.1 (78.1 to 78.2) |
| `long-small` | 6 frames | transeq -alternative | 10 | 103.6 (102.0 to 107.2) | 2.13 | 103.5 | 24.3 (24.2 to 24.3) |
| `long-small` | 6 frames | esl-translate -l 1 | 10 | 297.0 (295.4 to 298.8) | 6.10 | 296.9 | 4.6 (4.6 to 4.6) |
| `long-small` | 6 frames | esl-translate -l 20 | 10 | 176.5 (176.2 to 179.5) | 3.62 | 176.4 | 4.6 (4.6 to 4.6) |
| `long-small` | 6 frames | orfm -m 3 | 10 | 256.8 (252.5 to 257.7) | 5.27 | 256.7 | 48.1 (48.1 to 48.2) |
| `long-small` | 6 frames | orfm -m 96 | 10 | 93.2 (92.5 to 94.4) | 1.91 | 93.0 | 20.0 (20.0 to 20.1) |
| `long-large` | 1 frame | ribosome | 10 | 63.9 (63.3 to 68.0) | 1.00 | 64.2 | 10.4 (10.3 to 10.4) |
| `long-large` | 1 frame | seqkit | 10 | 288.4 (287.2 to 292.7) | 4.52 | 289.0 | 39.1 (34.4 to 43.6) |
| `long-large` | 1 frame | transeq | 10 | 151.1 (150.6 to 156.0) | 2.36 | 151.0 | 22.3 (22.3 to 22.4) |
| `long-large` | 1 frame | biopython | 10 | 2544.0 (2518.8 to 2589.3) | 39.82 | 2543.7 | 73.2 (73.2 to 73.2) |
| `long-large` | 6 frames | ribosome | 10 | 217.6 (215.6 to 219.6) | 1.00 | 218.1 | 10.4 (10.3 to 10.4) |
| `long-large` | 6 frames | seqkit | 10 | 1773.2 (1769.5 to 1780.7) | 8.15 | 1775.7 | 57.5 (48.7 to 62.7) |
| `long-large` | 6 frames | transeq | 10 | 287.5 (284.5 to 289.4) | 1.32 | 287.4 | 24.3 (24.3 to 24.3) |
| `long-large` | 6 frames | biopython | 10 | 14180.8 (14101.6 to 14327.7) | 65.17 | 14179.4 | 78.1 (78.1 to 78.2) |
| `long-large` | 6 frames | transeq -alternative | 10 | 436.4 (430.8 to 440.2) | 2.01 | 436.2 | 24.3 (24.3 to 24.4) |
| `long-large` | 6 frames | esl-translate -l 1 | 10 | 1470.0 (1464.1 to 1485.1) | 6.76 | 1469.8 | 4.6 (4.6 to 4.6) |
| `long-large` | 6 frames | esl-translate -l 20 | 10 | 875.3 (869.0 to 879.1) | 4.02 | 875.1 | 4.6 (4.6 to 4.6) |
| `long-large` | 6 frames | orfm -m 3 | 10 | 1234.3 (1219.9 to 1249.6) | 5.67 | 1234.2 | 48.4 (48.3 to 48.4) |
| `long-large` | 6 frames | orfm -m 96 | 10 | 415.9 (411.4 to 419.3) | 1.91 | 415.8 | 20.1 (20.1 to 20.2) |
| `one-record-large` | 1 frame | ribosome | 10 | 92.0 (90.0 to 94.1) | 1.00 | 92.2 | 65.0 (65.0 to 65.1) |
| `one-record-large` | 1 frame | seqkit | 10 | 314.0 (310.3 to 316.9) | 3.41 | 314.7 | 100.7 (100.0 to 102.7) |
| `one-record-large` | 1 frame | transeq | 10 | 173.9 (171.3 to 177.2) | 1.89 | 173.8 | 68.8 (68.8 to 68.8) |
| `one-record-large` | 1 frame | biopython | 10 | 2647.1 (2626.3 to 2665.7) | 28.76 | 2646.8 | 252.8 (252.7 to 252.8) |
| `one-record-large` | 6 frames | ribosome | 10 | 244.8 (237.5 to 248.1) | 1.00 | 245.0 | 65.1 (64.8 to 65.1) |
| `one-record-large` | 6 frames | seqkit | 10 | 1801.2 (1795.0 to 1816.9) | 7.36 | 1803.4 | 142.9 (141.1 to 143.3) |
| `one-record-large` | 6 frames | transeq | 10 | 326.0 (318.4 to 364.3) | 1.33 | 325.9 | 98.7 (98.7 to 98.7) |
| `one-record-large` | 6 frames | biopython | 10 | 14507.9 (14429.8 to 14581.3) | 59.26 | 14507.0 | 368.1 (368.1 to 368.1) |
| `one-record-large` | 6 frames | transeq -alternative | 10 | 473.8 (471.3 to 480.5) | 1.94 | 473.7 | 98.7 (98.7 to 98.7) |
| `one-record-large` | 6 frames | esl-translate -l 1 | 10 | 1505.0 (1501.2 to 1512.5) | 6.15 | 1504.8 | 31.6 (31.6 to 31.6) |
| `one-record-large` | 6 frames | esl-translate -l 20 | 10 | 899.0 (894.3 to 901.9) | 3.67 | 898.8 | 31.6 (31.6 to 31.6) |
| `one-record-large` | 6 frames | orfm -m 3 | 10 | 1243.8 (1228.4 to 1254.9) | 5.08 | 1243.6 | 417.3 (417.3 to 417.4) |
| `one-record-large` | 6 frames | orfm -m 96 | 10 | 440.9 (433.9 to 443.0) | 1.80 | 440.8 | 164.7 (164.6 to 164.7) |
| `very-short` | 1 frame | ribosome | 10 | 81.3 (80.1 to 81.9) | 1.00 | 81.5 | 2.8 (2.8 to 2.8) |
| `very-short` | 1 frame | seqkit | 10 | 191.0 (185.0 to 196.6) | 2.35 | 191.3 | 54.1 (47.7 to 58.5) |
| `very-short` | 1 frame | transeq | 10 | 1013.4 (1009.5 to 1018.2) | 12.47 | 1013.0 | 18.3 (18.3 to 18.3) |
| `very-short` | 1 frame | biopython | 10 | 2581.4 (2563.3 to 2612.7) | 31.76 | 2581.1 | 41.6 (41.6 to 41.6) |
| `very-short` | 6 frames | ribosome | 10 | 323.1 (319.7 to 323.9) | 1.00 | 323.8 | 2.8 (2.8 to 2.8) |
| `very-short` | 6 frames | seqkit | 10 | 953.7 (944.6 to 971.5) | 2.95 | 955.2 | 61.3 (55.2 to 69.1) |
| `very-short` | 6 frames | transeq | 10 | 2945.2 (2920.9 to 2976.5) | 9.11 | 2945.0 | 18.3 (18.3 to 18.3) |
| `very-short` | 6 frames | biopython | 10 | 13699.7 (13576.7 to 13744.7) | 42.40 | 13699.4 | 41.6 (41.6 to 41.6) |
| `very-short` | 6 frames | transeq -alternative | 10 | 2913.2 (2904.8 to 2932.2) | 9.02 | 2913.0 | 18.3 (18.3 to 18.3) |
| `very-short` | 6 frames | esl-translate -l 1 | 10 | 926.1 (923.2 to 929.2) | 2.87 | 926.0 | 1.6 (1.5 to 1.6) |
| `very-short` | 6 frames | orfm -m 3 | 10 | 753.0 (750.2 to 755.6) | 2.33 | 752.8 | 3.2 (3.1 to 3.2) |
| `only-n` | 1 frame | ribosome | 10 | 27.8 (27.4 to 28.2) | 1.00 | 28.0 | 10.3 (10.2 to 10.3) |
| `only-n` | 1 frame | seqkit | 10 | 40.8 (40.3 to 47.0) | 1.47 | 40.9 | 26.1 (23.5 to 33.3) |
| `only-n` | 1 frame | transeq | 10 | 45.4 (45.2 to 46.0) | 1.63 | 45.2 | 22.3 (22.3 to 22.4) |
| `only-n` | 1 frame | biopython | 10 | 1600.1 (1584.7 to 1614.8) | 57.53 | 1600.0 | 64.7 (64.7 to 64.7) |
| `only-n` | 6 frames | ribosome | 10 | 111.9 (111.7 to 112.8) | 1.00 | 112.2 | 10.4 (10.3 to 10.4) |
| `only-n` | 6 frames | seqkit | 10 | 189.9 (187.7 to 191.8) | 1.70 | 190.2 | 42.7 (37.7 to 47.6) |
| `only-n` | 6 frames | transeq | 10 | 74.2 (73.7 to 74.9) | 0.66 | 74.1 | 24.3 (24.3 to 24.3) |
| `only-n` | 6 frames | biopython | 10 | 8682.2 (8569.8 to 8804.0) | 77.57 | 8681.6 | 77.1 (77.1 to 77.2) |
| `only-n` | 6 frames | transeq -alternative | 10 | 104.2 (102.8 to 105.0) | 0.93 | 104.0 | 24.3 (24.3 to 24.3) |
| `only-n` | 6 frames | orfm -m 3 | 10 | 48.1 (47.5 to 48.8) | 0.43 | 48.0 | 16.8 (16.8 to 16.8) |
| `only-n` | 6 frames | orfm -m 96 | 10 | 48.3 (47.2 to 48.4) | 0.43 | 48.1 | 16.8 (16.7 to 16.8) |

## Reverse complement of FASTA, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | reverse complement | ribosome | 10 | 25.9 (25.4 to 26.5) | 1.00 | 26.0 | 7.5 (7.1 to 7.5) |
| `short-small` | reverse complement | seqkit | 10 | 75.9 (72.0 to 82.5) | 2.93 | 76.0 | 73.1 (72.3 to 73.7) |
| `short-small` | reverse complement | revseq | 10 | 117.2 (116.6 to 118.0) | 4.53 | 117.1 | 18.3 (18.3 to 18.3) |
| `short-small` | reverse complement | biopython | 10 | 225.4 (222.3 to 228.9) | 8.71 | 225.3 | 41.6 (41.6 to 41.6) |
| `short-large` | reverse complement | ribosome | 10 | 111.0 (108.4 to 112.5) | 1.00 | 111.1 | 7.4 (7.2 to 7.7) |
| `short-large` | reverse complement | seqkit | 10 | 192.0 (190.1 to 195.7) | 1.73 | 192.4 | 73.1 (72.1 to 73.7) |
| `short-large` | reverse complement | revseq | 10 | 521.2 (518.6 to 522.9) | 4.70 | 521.0 | 18.3 (18.3 to 18.3) |
| `short-large` | reverse complement | biopython | 10 | 505.0 (498.3 to 507.8) | 4.55 | 504.9 | 41.7 (41.7 to 41.7) |
| `long-small` | reverse complement | ribosome | 10 | 23.9 (23.1 to 24.6) | 1.00 | 24.1 | 18.7 (18.6 to 18.7) |
| `long-small` | reverse complement | seqkit | 10 | 73.7 (71.3 to 82.7) | 3.08 | 73.8 | 79.1 (78.4 to 80.0) |
| `long-small` | reverse complement | revseq | 10 | 69.6 (69.0 to 70.5) | 2.91 | 69.5 | 19.5 (19.4 to 19.5) |
| `long-small` | reverse complement | biopython | 10 | 219.2 (213.7 to 222.4) | 9.17 | 219.1 | 69.0 (69.0 to 69.0) |
| `long-large` | reverse complement | ribosome | 10 | 78.3 (77.0 to 83.0) | 1.00 | 78.7 | 18.7 (18.7 to 24.9) |
| `long-large` | reverse complement | seqkit | 10 | 185.9 (183.6 to 204.4) | 2.37 | 186.4 | 79.7 (78.5 to 80.0) |
| `long-large` | reverse complement | revseq | 10 | 276.7 (275.7 to 277.5) | 3.53 | 276.6 | 19.5 (19.5 to 19.5) |
| `long-large` | reverse complement | biopython | 10 | 423.7 (414.2 to 431.4) | 5.41 | 423.6 | 71.6 (71.6 to 71.6) |
| `one-record-large` | reverse complement | ribosome | 10 | 119.2 (113.3 to 123.6) | 1.00 | 119.5 | 124.5 (124.4 to 124.5) |
| `one-record-large` | reverse complement | seqkit | 10 | 227.2 (223.9 to 231.7) | 1.91 | 227.6 | 177.2 (176.6 to 178.0) |
| `one-record-large` | reverse complement | revseq | 10 | 286.0 (284.8 to 288.5) | 2.40 | 285.9 | 48.8 (48.8 to 48.9) |
| `one-record-large` | reverse complement | biopython | 10 | 477.8 (462.7 to 483.4) | 4.01 | 477.7 | 309.6 (309.6 to 309.6) |
| `very-short` | reverse complement | ribosome | 10 | 68.8 (68.1 to 71.1) | 1.00 | 69.0 | 6.9 (6.7 to 7.1) |
| `very-short` | reverse complement | seqkit | 10 | 107.9 (105.6 to 122.2) | 1.57 | 108.1 | 73.1 (72.3 to 73.8) |
| `very-short` | reverse complement | revseq | 10 | 765.5 (762.2 to 768.2) | 11.12 | 765.1 | 18.3 (18.3 to 18.3) |
| `very-short` | reverse complement | biopython | 10 | 652.5 (644.7 to 659.5) | 9.48 | 652.3 | 41.6 (41.6 to 41.6) |
| `only-n` | reverse complement | ribosome | 10 | 23.9 (23.2 to 24.5) | 1.00 | 24.1 | 18.6 (18.5 to 18.8) |
| `only-n` | reverse complement | seqkit | 10 | 75.2 (72.8 to 83.4) | 3.15 | 75.4 | 79.5 (78.8 to 80.0) |
| `only-n` | reverse complement | revseq | 10 | 69.4 (68.7 to 71.7) | 2.90 | 69.2 | 19.5 (19.5 to 19.5) |
| `only-n` | reverse complement | biopython | 10 | 216.0 (210.3 to 220.1) | 9.04 | 215.8 | 68.5 (68.5 to 68.6) |

## FASTA read, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | with validation | ribosome | 40 | 8.6 (8.5 to 8.7) | 1.00 | 8.7 | 2.2 (2.1 to 2.2) |
| `short-small` | with validation | needletail | 40 | 7.9 (7.7 to 8.0) | 0.92 | 7.8 | 1.8 (1.7 to 1.8) |
| `short-small` | with validation | seq_io | 40 | 8.2 (8.1 to 8.4) | 0.95 | 8.1 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | ribosome | 40 | 6.6 (6.4 to 7.0) | 1.00 | 6.7 | 2.2 (2.1 to 2.2) |
| `short-small` | without validation | needletail | 40 | 5.6 (5.4 to 5.9) | 0.84 | 5.4 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | seq_io | 40 | 5.8 (5.7 to 7.0) | 0.89 | 5.7 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | needletail, no copy | 40 | 4.4 (4.1 to 4.6) | 0.66 | 4.3 | 1.8 (1.7 to 1.8) |
| `short-small` | without validation | seq_io, no copy | 40 | 3.9 (3.7 to 4.2) | 0.60 | 3.8 | 1.8 (1.7 to 1.8) |
| `short-large` | with validation | ribosome | 40 | 34.3 (34.1 to 34.4) | 1.00 | 34.4 | 2.2 (2.0 to 2.2) |
| `short-large` | with validation | needletail | 40 | 33.5 (33.3 to 33.8) | 0.98 | 33.4 | 1.8 (1.7 to 1.8) |
| `short-large` | with validation | seq_io | 40 | 35.3 (35.1 to 35.9) | 1.03 | 35.1 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | ribosome | 40 | 24.7 (24.5 to 26.0) | 1.00 | 24.9 | 2.2 (2.0 to 2.2) |
| `short-large` | without validation | needletail | 40 | 22.5 (22.3 to 25.5) | 0.91 | 22.4 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | seq_io | 40 | 24.1 (23.8 to 26.9) | 0.97 | 23.9 | 1.8 (1.7 to 1.8) |
| `short-large` | without validation | needletail, no copy | 40 | 16.8 (16.6 to 19.6) | 0.68 | 16.7 | 1.7 (1.7 to 1.8) |
| `short-large` | without validation | seq_io, no copy | 40 | 14.8 (14.5 to 17.7) | 0.60 | 14.7 | 1.8 (1.7 to 1.8) |
| `long-small` | with validation | ribosome | 40 | 11.7 (11.3 to 12.7) | 1.00 | 11.8 | 9.4 (9.3 to 9.4) |
| `long-small` | with validation | needletail | 40 | 10.2 (9.5 to 11.1) | 0.87 | 10.0 | 9.2 (9.2 to 9.3) |
| `long-small` | with validation | seq_io | 40 | 9.3 (8.7 to 12.7) | 0.80 | 9.2 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | ribosome | 40 | 9.6 (9.1 to 10.1) | 1.00 | 9.7 | 9.4 (9.2 to 9.4) |
| `long-small` | without validation | needletail | 40 | 8.1 (7.6 to 11.7) | 0.84 | 8.0 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | seq_io | 40 | 7.3 (6.7 to 9.0) | 0.76 | 7.1 | 9.2 (9.2 to 9.3) |
| `long-small` | without validation | needletail, no copy | 40 | 4.8 (4.5 to 5.1) | 0.50 | 4.7 | 6.2 (6.2 to 6.3) |
| `long-small` | without validation | seq_io, no copy | 40 | 4.7 (4.2 to 5.1) | 0.49 | 4.6 | 6.2 (6.2 to 6.3) |
| `long-large` | with validation | ribosome | 40 | 33.4 (32.6 to 34.2) | 1.00 | 33.6 | 9.4 (9.3 to 9.5) |
| `long-large` | with validation | needletail | 40 | 29.9 (29.1 to 30.2) | 0.89 | 29.7 | 9.2 (9.2 to 9.3) |
| `long-large` | with validation | seq_io | 40 | 25.9 (25.0 to 26.2) | 0.77 | 25.8 | 9.3 (9.2 to 9.3) |
| `long-large` | without validation | ribosome | 40 | 24.4 (23.1 to 25.1) | 1.00 | 24.5 | 9.4 (9.4 to 9.4) |
| `long-large` | without validation | needletail | 40 | 19.5 (19.1 to 20.0) | 0.80 | 19.4 | 9.2 (9.2 to 9.3) |
| `long-large` | without validation | seq_io | 40 | 15.5 (14.8 to 15.9) | 0.63 | 15.4 | 9.3 (9.2 to 9.3) |
| `long-large` | without validation | needletail, no copy | 40 | 12.8 (12.5 to 13.0) | 0.53 | 12.7 | 6.3 (6.2 to 6.3) |
| `long-large` | without validation | seq_io, no copy | 40 | 11.9 (11.3 to 12.1) | 0.49 | 11.8 | 6.2 (6.2 to 6.3) |
| `one-record-large` | with validation | ribosome | 40 | 59.1 (55.3 to 61.7) | 1.00 | 59.2 | 64.3 (64.1 to 64.3) |
| `one-record-large` | with validation | needletail | 40 | 53.0 (50.3 to 54.4) | 0.90 | 52.9 | 69.3 (69.2 to 69.3) |
| `one-record-large` | with validation | seq_io | 40 | 48.7 (46.1 to 50.9) | 0.82 | 48.6 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | ribosome | 40 | 47.6 (44.5 to 49.6) | 1.00 | 47.7 | 64.3 (64.1 to 64.3) |
| `one-record-large` | without validation | needletail | 40 | 42.1 (39.4 to 44.7) | 0.89 | 42.0 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | seq_io | 40 | 38.0 (35.7 to 40.3) | 0.80 | 37.9 | 69.3 (69.2 to 69.3) |
| `one-record-large` | without validation | needletail, no copy | 40 | 26.6 (24.8 to 28.8) | 0.56 | 26.5 | 39.2 (39.2 to 39.3) |
| `one-record-large` | without validation | seq_io, no copy | 40 | 25.3 (23.7 to 26.7) | 0.53 | 25.2 | 39.3 (39.2 to 39.3) |
| `very-short` | with validation | ribosome | 40 | 22.2 (22.1 to 22.9) | 1.00 | 22.4 | 2.2 (2.0 to 2.2) |
| `very-short` | with validation | needletail | 40 | 17.4 (17.2 to 17.8) | 0.78 | 17.2 | 1.8 (1.7 to 1.8) |
| `very-short` | with validation | seq_io | 40 | 14.9 (14.8 to 15.1) | 0.67 | 14.8 | 1.7 (1.7 to 1.8) |
| `very-short` | without validation | ribosome | 40 | 21.0 (20.9 to 21.8) | 1.00 | 21.2 | 2.2 (2.0 to 2.2) |
| `very-short` | without validation | needletail | 40 | 14.1 (13.9 to 15.6) | 0.67 | 14.0 | 1.7 (1.7 to 1.8) |
| `very-short` | without validation | seq_io | 40 | 11.3 (11.1 to 11.4) | 0.54 | 11.2 | 1.8 (1.7 to 1.8) |
| `very-short` | without validation | needletail, no copy | 40 | 13.9 (13.7 to 14.1) | 0.66 | 13.8 | 1.8 (1.7 to 1.8) |
| `very-short` | without validation | seq_io, no copy | 40 | 10.8 (10.7 to 12.7) | 0.51 | 10.7 | 1.8 (1.7 to 1.8) |
| `only-n` | with validation | ribosome | 40 | 11.5 (11.1 to 12.1) | 1.00 | 11.6 | 9.4 (9.2 to 9.4) |
| `only-n` | with validation | needletail | 40 | 9.8 (9.5 to 10.7) | 0.85 | 9.7 | 9.2 (9.2 to 9.3) |
| `only-n` | with validation | seq_io | 40 | 9.1 (8.7 to 11.4) | 0.79 | 9.0 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | ribosome | 40 | 9.6 (9.2 to 10.1) | 1.00 | 9.7 | 9.4 (9.2 to 9.4) |
| `only-n` | without validation | needletail | 40 | 7.9 (7.4 to 8.3) | 0.83 | 7.8 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | seq_io | 40 | 7.2 (6.6 to 7.5) | 0.75 | 7.1 | 9.2 (9.2 to 9.3) |
| `only-n` | without validation | needletail, no copy | 40 | 4.8 (4.5 to 5.2) | 0.50 | 4.7 | 6.2 (6.2 to 6.3) |
| `only-n` | without validation | seq_io, no copy | 40 | 4.6 (4.2 to 5.1) | 0.48 | 4.5 | 6.2 (6.2 to 6.3) |

## FASTA to protein FASTA, Ribosome with 1 or more threads and SeqKit with 4 threads

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | 1 frame | ribosome | 10 | 19.0 (18.8 to 20.0) | 1.00 | 19.3 | 3.0 (2.8 to 3.2) |
| `short-small` | 1 frame | ribosome --threads=2 | 10 | 13.4 (13.2 to 14.0) | 0.71 | 23.0 | 7.5 (7.3 to 7.9) |
| `short-small` | 1 frame | ribosome --threads=4 | 10 | 13.5 (13.2 to 14.6) | 0.71 | 26.1 | 9.1 (8.9 to 9.7) |
| `short-small` | 1 frame | ribosome --threads=max | 10 | 13.4 (13.0 to 14.5) | 0.71 | 25.4 | 8.7 (8.3 to 9.0) |
| `short-small` | 1 frame | seqkit | 10 | 81.2 (80.2 to 84.7) | 4.28 | 87.9 | 24.9 (24.6 to 35.5) |
| `short-small` | 6 frames | ribosome | 10 | 64.4 (63.8 to 64.6) | 1.00 | 64.8 | 3.0 (2.8 to 3.1) |
| `short-small` | 6 frames | ribosome --threads=2 | 10 | 33.9 (33.4 to 36.8) | 0.53 | 63.6 | 7.9 (7.7 to 8.1) |
| `short-small` | 6 frames | ribosome --threads=4 | 10 | 21.5 (20.7 to 23.3) | 0.33 | 67.1 | 9.6 (9.2 to 9.8) |
| `short-small` | 6 frames | ribosome --threads=max | 10 | 21.7 (20.5 to 26.7) | 0.34 | 66.9 | 9.3 (9.0 to 9.9) |
| `short-small` | 6 frames | seqkit | 10 | 424.8 (422.3 to 429.9) | 6.59 | 435.4 | 49.8 (48.8 to 60.1) |
| `short-large` | 1 frame | ribosome | 10 | 84.4 (84.2 to 84.6) | 1.00 | 84.8 | 3.0 (2.8 to 3.1) |
| `short-large` | 1 frame | ribosome --threads=2 | 10 | 49.2 (48.7 to 51.9) | 0.58 | 91.3 | 7.6 (7.3 to 7.7) |
| `short-large` | 1 frame | ribosome --threads=4 | 10 | 45.3 (44.9 to 46.3) | 0.54 | 95.7 | 9.0 (8.7 to 9.4) |
| `short-large` | 1 frame | ribosome --threads=max | 10 | 45.3 (45.1 to 45.8) | 0.54 | 95.2 | 8.7 (8.4 to 9.0) |
| `short-large` | 1 frame | seqkit | 10 | 335.6 (334.4 to 337.4) | 3.98 | 346.1 | 48.5 (47.1 to 49.7) |
| `short-large` | 6 frames | ribosome | 10 | 311.0 (309.7 to 313.0) | 1.00 | 312.2 | 3.0 (2.8 to 3.1) |
| `short-large` | 6 frames | ribosome --threads=2 | 10 | 148.3 (146.7 to 153.3) | 0.48 | 291.9 | 7.8 (7.5 to 8.1) |
| `short-large` | 6 frames | ribosome --threads=4 | 10 | 82.9 (80.8 to 87.1) | 0.27 | 296.5 | 9.6 (9.3 to 10.4) |
| `short-large` | 6 frames | ribosome --threads=max | 10 | 85.1 (81.6 to 92.5) | 0.27 | 300.8 | 9.8 (9.3 to 10.4) |
| `short-large` | 6 frames | seqkit | 10 | 2003.7 (1998.9 to 2005.9) | 6.44 | 2035.8 | 50.5 (49.6 to 61.0) |
| `long-small` | 1 frame | ribosome | 10 | 17.5 (17.2 to 18.7) | 1.00 | 19.5 | 10.5 (10.2 to 11.3) |
| `long-small` | 1 frame | ribosome --threads=2 | 10 | 16.9 (16.8 to 18.4) | 0.96 | 22.6 | 16.2 (15.8 to 16.2) |
| `long-small` | 1 frame | ribosome --threads=4 | 10 | 16.0 (15.4 to 19.1) | 0.91 | 24.7 | 18.6 (18.4 to 19.3) |
| `long-small` | 1 frame | ribosome --threads=max | 10 | 15.6 (15.2 to 18.9) | 0.89 | 23.8 | 17.3 (17.2 to 18.2) |
| `long-small` | 1 frame | seqkit | 10 | 73.2 (71.8 to 74.3) | 4.18 | 79.4 | 25.0 (24.1 to 26.1) |
| `long-small` | 6 frames | ribosome | 10 | 48.9 (48.3 to 49.2) | 1.00 | 50.8 | 10.7 (10.3 to 11.5) |
| `long-small` | 6 frames | ribosome --threads=2 | 10 | 32.3 (32.1 to 32.6) | 0.66 | 52.6 | 16.1 (15.8 to 16.9) |
| `long-small` | 6 frames | ribosome --threads=4 | 10 | 24.2 (23.8 to 24.9) | 0.49 | 55.3 | 18.6 (18.4 to 19.5) |
| `long-small` | 6 frames | ribosome --threads=max | 10 | 24.8 (23.4 to 26.5) | 0.51 | 55.3 | 18.6 (18.5 to 18.7) |
| `long-small` | 6 frames | seqkit | 10 | 377.0 (372.7 to 382.0) | 7.70 | 384.3 | 44.0 (34.0 to 52.3) |
| `long-large` | 1 frame | ribosome | 10 | 63.6 (63.0 to 64.2) | 1.00 | 65.5 | 10.9 (10.2 to 11.3) |
| `long-large` | 1 frame | ribosome --threads=2 | 10 | 42.5 (41.9 to 43.9) | 0.67 | 72.4 | 25.0 (24.8 to 25.2) |
| `long-large` | 1 frame | ribosome --threads=4 | 10 | 40.6 (39.3 to 42.2) | 0.64 | 76.2 | 27.5 (27.2 to 28.6) |
| `long-large` | 1 frame | ribosome --threads=max | 10 | 40.1 (39.8 to 41.5) | 0.63 | 76.3 | 26.5 (26.3 to 27.6) |
| `long-large` | 1 frame | seqkit | 10 | 290.7 (286.5 to 294.2) | 4.57 | 298.1 | 41.0 (33.2 to 49.6) |
| `long-large` | 6 frames | ribosome | 10 | 218.3 (216.2 to 226.9) | 1.00 | 220.8 | 10.4 (10.2 to 11.3) |
| `long-large` | 6 frames | ribosome --threads=2 | 10 | 120.6 (118.9 to 121.9) | 0.55 | 224.3 | 25.1 (24.7 to 26.0) |
| `long-large` | 6 frames | ribosome --threads=4 | 10 | 70.0 (68.9 to 72.8) | 0.32 | 227.5 | 27.4 (27.2 to 28.5) |
| `long-large` | 6 frames | ribosome --threads=max | 10 | 69.6 (68.7 to 73.3) | 0.32 | 227.4 | 27.5 (27.2 to 27.7) |
| `long-large` | 6 frames | seqkit | 10 | 1776.4 (1775.2 to 1780.4) | 8.14 | 1789.5 | 54.9 (45.4 to 64.1) |
| `one-record-large` | 1 frame | ribosome | 10 | 87.6 (85.3 to 89.3) | 1.00 | 99.6 | 65.3 (65.1 to 66.3) |
| `one-record-large` | 1 frame | ribosome --threads=2 | 10 | 71.7 (70.5 to 73.8) | 0.82 | 96.4 | 66.6 (66.2 to 66.7) |
| `one-record-large` | 1 frame | ribosome --threads=4 | 10 | 65.7 (64.5 to 67.5) | 0.75 | 98.8 | 66.9 (66.4 to 67.2) |
| `one-record-large` | 1 frame | ribosome --threads=max | 10 | 66.8 (64.7 to 68.7) | 0.76 | 99.0 | 66.7 (66.3 to 67.4) |
| `one-record-large` | 1 frame | seqkit | 10 | 314.6 (312.1 to 315.6) | 3.59 | 331.5 | 100.9 (100.3 to 103.2) |
| `one-record-large` | 6 frames | ribosome | 10 | 240.6 (239.2 to 243.3) | 1.00 | 253.2 | 65.2 (65.0 to 65.7) |
| `one-record-large` | 6 frames | ribosome --threads=2 | 10 | 150.5 (148.7 to 153.0) | 0.63 | 248.1 | 66.4 (66.2 to 66.6) |
| `one-record-large` | 6 frames | ribosome --threads=4 | 10 | 105.2 (104.7 to 125.8) | 0.44 | 249.3 | 66.9 (66.3 to 67.2) |
| `one-record-large` | 6 frames | ribosome --threads=max | 10 | 105.1 (103.4 to 108.2) | 0.44 | 249.4 | 66.7 (66.5 to 66.9) |
| `one-record-large` | 6 frames | seqkit | 10 | 1817.1 (1806.1 to 1822.5) | 7.55 | 1843.2 | 170.3 (142.8 to 172.1) |
| `very-short` | 1 frame | ribosome | 10 | 81.8 (81.6 to 84.4) | 1.00 | 82.3 | 3.0 (2.9 to 3.1) |
| `very-short` | 1 frame | ribosome --threads=2 | 10 | 42.1 (41.4 to 43.6) | 0.51 | 79.1 | 10.3 (9.7 to 10.6) |
| `very-short` | 1 frame | ribosome --threads=4 | 10 | 34.4 (34.1 to 36.4) | 0.42 | 84.0 | 11.4 (11.1 to 11.9) |
| `very-short` | 1 frame | ribosome --threads=max | 10 | 34.6 (34.3 to 36.3) | 0.42 | 83.9 | 11.3 (10.6 to 11.6) |
| `very-short` | 1 frame | seqkit | 10 | 187.6 (186.2 to 191.2) | 2.29 | 198.6 | 49.9 (48.9 to 60.9) |
| `very-short` | 6 frames | ribosome | 10 | 322.7 (321.8 to 323.4) | 1.00 | 324.0 | 2.9 (2.8 to 3.1) |
| `very-short` | 6 frames | ribosome --threads=2 | 10 | 140.2 (137.0 to 142.4) | 0.43 | 270.2 | 10.8 (10.0 to 11.1) |
| `very-short` | 6 frames | ribosome --threads=4 | 10 | 75.3 (74.3 to 81.4) | 0.23 | 271.0 | 12.3 (11.5 to 14.3) |
| `very-short` | 6 frames | ribosome --threads=max | 10 | 79.9 (76.0 to 87.8) | 0.25 | 281.9 | 12.5 (11.7 to 12.9) |
| `very-short` | 6 frames | seqkit | 10 | 917.6 (914.8 to 922.6) | 2.84 | 959.0 | 51.1 (50.2 to 61.4) |
| `only-n` | 1 frame | ribosome | 10 | 27.7 (27.3 to 29.5) | 1.00 | 29.5 | 11.2 (10.4 to 11.5) |
| `only-n` | 1 frame | ribosome --threads=2 | 10 | 22.2 (21.6 to 24.7) | 0.80 | 33.1 | 16.0 (15.9 to 17.2) |
| `only-n` | 1 frame | ribosome --threads=4 | 10 | 19.1 (18.2 to 21.3) | 0.69 | 35.4 | 18.6 (18.4 to 19.7) |
| `only-n` | 1 frame | ribosome --threads=max | 10 | 19.1 (18.8 to 21.5) | 0.69 | 34.1 | 17.5 (17.2 to 18.4) |
| `only-n` | 1 frame | seqkit | 10 | 44.1 (40.3 to 51.3) | 1.59 | 50.7 | 31.5 (24.4 to 34.1) |
| `only-n` | 6 frames | ribosome | 10 | 111.9 (111.6 to 112.7) | 1.00 | 114.2 | 10.5 (10.3 to 11.5) |
| `only-n` | 6 frames | ribosome --threads=2 | 10 | 64.9 (64.7 to 65.9) | 0.58 | 117.9 | 15.9 (15.7 to 16.9) |
| `only-n` | 6 frames | ribosome --threads=4 | 10 | 40.6 (40.2 to 46.8) | 0.36 | 120.8 | 18.6 (18.4 to 19.6) |
| `only-n` | 6 frames | ribosome --threads=max | 10 | 40.7 (39.8 to 45.8) | 0.36 | 120.6 | 18.5 (18.2 to 19.5) |
| `only-n` | 6 frames | seqkit | 10 | 188.9 (185.6 to 191.9) | 1.69 | 195.7 | 41.4 (34.6 to 51.7) |

## ORF search in the forward strand, one thread

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-small` | minimum of 30 bases | ribosome | 10 | 156.9 (154.4 to 169.2) | 1.00 | 157.1 | 36.7 (36.6 to 37.8) |
| `short-small` | minimum of 30 bases | orfipy | 10 | 695.6 (692.7 to 704.1) | 4.43 | 695.8 | 17.6 (17.6 to 17.6) |
| `short-large` | minimum of 30 bases | ribosome | 10 | 783.1 (772.7 to 816.0) | 1.00 | 784.2 | 167.7 (159.3 to 169.2) |
| `short-large` | minimum of 30 bases | orfipy | 10 | 3237.6 (3196.6 to 3255.4) | 4.13 | 3237.4 | 17.6 (17.6 to 17.6) |
| `long-small` | minimum of 30 bases | ribosome | 10 | 130.2 (127.7 to 132.4) | 1.00 | 130.6 | 35.8 (34.9 to 40.0) |
| `long-small` | minimum of 30 bases | orfipy | 10 | 730.1 (724.7 to 736.6) | 5.61 | 730.2 | 80.0 (80.0 to 80.0) |
| `long-large` | minimum of 30 bases | ribosome | 10 | 610.5 (601.3 to 619.1) | 1.00 | 611.5 | 163.5 (152.8 to 170.8) |
| `long-large` | minimum of 30 bases | orfipy | 10 | 3332.9 (3307.3 to 3368.5) | 5.46 | 3333.0 | 92.8 (92.8 to 92.8) |
| `one-record-large` | minimum of 30 bases | ribosome | 10 | 671.2 (659.1 to 687.2) | 1.00 | 672.3 | 245.8 (235.2 to 264.8) |
| `one-record-large` | minimum of 30 bases | orfipy | 10 | 3566.4 (3534.2 to 3615.1) | 5.31 | 3566.5 | 498.5 (498.4 to 498.5) |
| `very-short` | minimum of 3 bases | ribosome | 10 | 295.5 (269.7 to 297.5) | 1.00 | 296.0 | 79.9 (79.5 to 80.1) |
| `very-short` | minimum of 3 bases | orfipy | 10 | 2137.4 (2127.3 to 2151.6) | 7.23 | 2137.3 | 17.5 (17.4 to 17.5) |

## ORF search in the forward strand, without a limit for threads and processes

| Input | Work | Tool | Samples | Wall ms | Time ratio | CPU ms | Peak MB |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `short-large` | minimum of 30 bases | ribosome | 10 | 453.9 (447.1 to 464.9) | 1.00 | 868.7 | 167.3 (163.6 to 181.3) |
| `short-large` | minimum of 30 bases | orfipy | 10 | 1507.3 (1478.0 to 1543.7) | 3.32 | 4377.2 | 81.7 (81.6 to 81.9) |
| `long-large` | minimum of 30 bases | ribosome | 10 | 409.4 (406.5 to 420.2) | 1.00 | 627.4 | 172.1 (161.6 to 184.7) |
| `long-large` | minimum of 30 bases | orfipy | 10 | 3623.7 (3555.9 to 3702.1) | 8.85 | 3695.3 | 266.1 (266.1 to 266.2) |
