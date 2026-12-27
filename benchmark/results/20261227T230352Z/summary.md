# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 842.7 (836.6 to 848.2) | 1.4% | 118.66 (117.90 to 119.53) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 480.8 (474.9 to 488.4) | 2.8% | 208.03 (204.73 to 210.55) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 81069.5 (80883.0 to 81713.0) | 1.0% | 123.35 (122.38 to 123.64) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 22581.0 (22386.0 to 26502.0) | 18.2% | 442.86 (377.33 to 446.70) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 7970543.0 (7949239.0 to 8004072.0) | 0.7% | 125.47 (124.94 to 125.80) | 2015233 (2015232 to 2015236) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 651136.5 (633666.0 to 660737.0) | 4.2% | 1535.87 (1513.46 to 1578.12) | 1009011 (1009010 to 1009102) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 847.3 (845.3 to 850.2) | 0.6% | 118.02 (117.61 to 118.30) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 483.0 (478.0 to 541.3) | 13.1% | 207.06 (184.72 to 209.21) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 80059.0 (79288.0 to 80910.0) | 2.0% | 124.91 (123.59 to 126.12) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22611.5 (22569.0 to 22920.0) | 1.6% | 442.25 (436.30 to 443.09) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 219.8 (219.3 to 220.9) | 0.7% | 454.99 (452.74 to 455.95) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 21080.0 (21018.0 to 21160.0) | 0.7% | 474.38 (472.58 to 475.79) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 531827.0 (522570.0 to 544322.0) | 4.1% | 1880.34 (1837.15 to 1913.62) | 832 (832 to 834) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 217.8 (216.6 to 218.1) | 0.7% | 459.11 (458.45 to 461.74) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20907.5 (20846.0 to 21011.0) | 0.8% | 478.30 (475.95 to 479.72) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 394.8 (393.3 to 396.7) | 0.9% | 253.31 (252.10 to 254.23) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 70.0 (67.9 to 71.0) | 4.5% | 1429.51 (1408.01 to 1473.57) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 37981.5 (37833.0 to 38165.0) | 0.9% | 263.28 (262.02 to 264.32) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4856.0 (4779.0 to 4924.0) | 3.0% | 2059.22 (2030.67 to 2092.41) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3866664.0 (3860096.0 to 3892549.0) | 0.8% | 258.62 (256.90 to 259.06) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 243951.0 (235054.0 to 248751.0) | 5.6% | 4099.55 (4020.08 to 4254.35) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 395.8 (395.6 to 409.6) | 3.5% | 252.63 (244.15 to 252.81) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 67.5 (67.0 to 69.3) | 3.4% | 1482.41 (1442.93 to 1492.69) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 38220.5 (37773.0 to 38648.0) | 2.3% | 261.65 (258.75 to 264.74) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4838.5 (4830.0 to 4853.0) | 0.5% | 2066.70 (2060.78 to 2070.21) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 409.4 (406.0 to 411.6) | 1.4% | 244.25 (242.94 to 246.28) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 70.8 (70.4 to 71.1) | 1.1% | 1412.79 (1405.60 to 1420.68) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 39126.5 (38922.0 to 39390.0) | 1.2% | 255.58 (253.87 to 256.92) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4889.5 (4876.0 to 6436.0) | 31.9% | 2045.07 (1553.77 to 2050.88) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3950506.5 (3883239.0 to 5412755.0) | 38.7% | 253.13 (184.75 to 257.52) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 246523.0 (229498.0 to 259548.0) | 12.2% | 4056.53 (3852.85 to 4357.34) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 458.4 (450.7 to 566.7) | 25.3% | 218.12 (176.47 to 221.88) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 71.6 (71.3 to 72.4) | 1.5% | 1396.29 (1380.91 to 1401.53) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 88646.0 (88403.0 to 92370.0) | 4.5% | 112.81 (108.26 to 113.12) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4871.5 (4856.0 to 5380.0) | 10.8% | 2052.69 (1858.87 to 2059.17) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 148.8 (148.0 to 149.4) | 0.9% | 671.91 (669.36 to 675.76) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 197.1 (137.1 to 199.3) | 31.6% | 507.41 (501.68 to 729.14) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 14131.5 (14088.0 to 14292.0) | 1.4% | 707.62 (699.70 to 709.82) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1283.0 (1268.0 to 1305.0) | 2.9% | 7793.88 (7660.72 to 7885.53) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 1408628.5 (1379674.0 to 1418842.0) | 2.8% | 709.91 (704.80 to 724.81) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 120403.0 (118805.0 to 141321.0) | 18.7% | 8305.51 (7076.09 to 8417.15) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 148.4 (147.6 to 149.9) | 1.5% | 673.80 (666.98 to 677.41) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 195.9 (134.5 to 196.5) | 31.6% | 510.53 (508.91 to 743.55) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 14180.5 (14105.0 to 14316.0) | 1.5% | 705.22 (698.51 to 708.98) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1286.5 (1283.0 to 1297.0) | 1.1% | 7772.00 (7707.66 to 7794.41) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 13012816.0 (12939062.0 to 13255331.0) | 2.4% | 46.99 (46.13 to 47.26) | 23543800 (23543794 to 23543812) | 12531 (12531 to 12531) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1244904.0 (1230208.0 to 1320265.0) | 7.2% | 491.19 (463.15 to 497.05) | 713150 (713147 to 713151) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 13350045.5 (13326260.0 to 13485986.0) | 1.2% | 45.70 (45.23 to 45.77) | 30349973 (30349954 to 30349981) | 10182 (10182 to 10182) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1188142.5 (1173223.0 to 1217671.0) | 3.7% | 513.40 (500.95 to 519.93) | 675917 (675914 to 675918) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 12727620.5 (12655577.0 to 12828489.0) | 1.4% | 48.05 (47.67 to 48.32) | 23543710 (23543703 to 23543720) | 12529 (12529 to 12529) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1194502.0 (1181439.0 to 1215647.0) | 2.9% | 511.92 (503.01 to 517.57) | 712821 (712819 to 775989) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 13159232.5 (13056652.0 to 15914156.0) | 21.7% | 46.36 (38.33 to 46.72) | 30349884 (30349870 to 30349895) | 10180 (10180 to 10180) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1112376.0 (1109131.0 to 1140134.0) | 2.8% | 548.38 (535.02 to 549.98) | 675587 (675587 to 675588) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 604032.5 (598394.0 to 620846.0) | 3.7% | 1012.35 (984.91 to 1021.87) | 69578 (69578 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 487655.0 (476482.0 to 514541.0) | 7.8% | 1250.88 (1185.52 to 1280.21) | 69578 (69577 to 69579) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 905.7 (903.7 to 914.9) | 1.2% | 110.41 (109.30 to 110.65) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 690.3 (678.0 to 695.4) | 2.5% | 144.87 (143.79 to 147.50) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 85112.5 (84933.0 to 85249.0) | 0.4% | 117.49 (117.30 to 117.74) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25456.0 (25423.0 to 25545.0) | 0.5% | 392.84 (391.47 to 393.34) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 8370585.0 (8352241.0 to 8398886.0) | 0.6% | 119.47 (119.06 to 119.73) | 4030465 (4030464 to 4030469) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 847045.5 (841511.0 to 851153.0) | 1.1% | 1180.57 (1174.88 to 1188.34) | 2017185 (2017184 to 2017193) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 922.2 (920.5 to 930.5) | 1.1% | 108.44 (107.47 to 108.63) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 715.0 (708.2 to 842.4) | 18.8% | 139.87 (118.71 to 141.21) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 85060.0 (85002.0 to 85863.0) | 1.0% | 117.56 (116.46 to 117.64) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25367.5 (25277.0 to 25583.0) | 1.2% | 394.21 (390.89 to 395.62) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 236.8 (235.5 to 241.2) | 2.4% | 422.16 (414.56 to 424.54) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22408.5 (22399.0 to 22504.0) | 0.5% | 446.25 (444.36 to 446.45) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 781053.5 (772367.0 to 799281.0) | 3.4% | 1280.38 (1251.12 to 1294.72) | 832 (832 to 834) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 238.7 (236.9 to 239.4) | 1.0% | 418.95 (417.75 to 422.07) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22614.5 (22528.0 to 23081.0) | 2.4% | 442.19 (433.25 to 443.90) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 779.6 (767.2 to 802.6) | 4.5% | 128.28 (124.59 to 130.34) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 373.7 (372.4 to 375.2) | 0.7% | 267.59 (266.49 to 268.50) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5382.5 (5362.0 to 5400.0) | 0.7% | 1857.93 (1851.83 to 1865.08) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 84712.0 (84591.0 to 84859.0) | 0.3% | 118.05 (117.84 to 118.22) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 451363.5 (450907.0 to 452321.0) | 0.3% | 2215.51 (2210.82 to 2217.75) | 335872 (335872 to 335873) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8537808.0 (8514075.0 to 9638783.0) | 13.2% | 117.12 (103.75 to 117.45) | 335952 (335952 to 335953) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 930.8 (904.4 to 939.1) | 3.7% | 107.43 (106.49 to 110.57) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 385.0 (383.9 to 386.9) | 0.8% | 259.71 (258.49 to 260.49) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 27686.5 (27015.0 to 28052.0) | 3.7% | 361.19 (356.48 to 370.16) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 97322.0 (97123.0 to 97905.0) | 0.8% | 102.75 (102.14 to 102.96) | 3536 (3536 to 3536) | 2 (2 to 2) |
