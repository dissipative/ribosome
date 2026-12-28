# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 70.9 (70.5 to 71.5) | 1.5% | 1409.78 (1397.78 to 1419.53) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 444.6 (441.0 to 450.6) | 2.2% | 224.95 (221.93 to 226.75) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 4821.0 (4802.0 to 4829.0) | 0.6% | 2074.35 (2070.94 to 2082.37) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 22004.5 (21976.0 to 22039.0) | 0.3% | 454.45 (453.74 to 455.05) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 434734.0 (434357.0 to 435887.0) | 0.4% | 2300.26 (2294.17 to 2302.25) | 1007617 (1007616 to 1007618) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 624266.0 (621318.0 to 627240.0) | 0.9% | 1601.89 (1594.29 to 1609.48) | 1009010 (1009008 to 1009039) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 69.7 (69.3 to 70.0) | 1.0% | 1434.90 (1428.29 to 1442.50) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 468.6 (466.6 to 473.2) | 1.4% | 213.42 (211.31 to 214.30) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 4812.0 (4795.0 to 4853.0) | 1.2% | 2078.22 (2060.70 to 2085.52) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22170.0 (22107.0 to 22219.0) | 0.5% | 451.06 (450.07 to 452.36) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 215.7 (214.8 to 216.0) | 0.6% | 463.63 (463.05 to 465.45) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20640.5 (20626.0 to 20645.0) | 0.1% | 484.49 (484.37 to 484.82) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 530016.0 (525498.0 to 533440.0) | 1.5% | 1886.78 (1874.63 to 1902.96) | 834 (832 to 844) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 213.4 (212.8 to 213.5) | 0.3% | 468.69 (468.28 to 470.03) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20422.5 (20416.0 to 20436.0) | 0.1% | 489.66 (489.33 to 489.81) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 25.9 (25.9 to 25.9) | 0.1% | 3856.43 (3853.60 to 3858.28) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 82.0 (81.6 to 82.7) | 1.3% | 1219.93 (1209.40 to 1225.54) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2370.0 (2370.0 to 2372.0) | 0.1% | 4219.59 (4216.21 to 4219.87) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6242.0 (6241.0 to 6246.0) | 0.1% | 1601.99 (1600.90 to 1602.43) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241206.0 (241095.0 to 241638.0) | 0.2% | 4145.84 (4138.42 to 4147.74) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240624.0 (240475.0 to 241465.0) | 0.4% | 4155.86 (4141.39 to 4158.44) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.3 (26.3 to 26.3) | 0.2% | 3801.70 (3799.29 to 3805.04) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 81.7 (81.4 to 82.2) | 1.0% | 1223.79 (1216.68 to 1229.14) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2369.0 (2368.0 to 2376.0) | 0.3% | 4220.77 (4209.32 to 4222.90) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6243.5 (6240.0 to 6261.0) | 0.3% | 1601.72 (1597.18 to 1602.63) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.0 (26.0 to 26.0) | 0.2% | 3849.82 (3843.54 to 3851.09) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 81.7 (81.4 to 82.1) | 0.8% | 1223.38 (1218.15 to 1228.11) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2371.0 (2370.0 to 2375.0) | 0.2% | 4218.02 (4210.64 to 4220.14) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6246.0 (6241.0 to 6247.0) | 0.1% | 1601.05 (1600.88 to 1602.29) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241162.5 (240984.0 to 241336.0) | 0.1% | 4146.58 (4143.60 to 4149.66) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240735.5 (240125.0 to 241388.0) | 0.5% | 4153.93 (4142.70 to 4164.50) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 25.9 (25.9 to 25.9) | 0.2% | 3859.81 (3853.59 to 3862.58) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.0 (81.6 to 82.0) | 0.5% | 1220.26 (1219.14 to 1225.85) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2369.0 (2369.0 to 2369.0) | 0.0% | 4221.27 (4220.45 to 4221.60) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6242.0 (6240.0 to 6248.0) | 0.1% | 1602.00 (1600.59 to 1602.60) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 45.4 (45.3 to 46.2) | 2.0% | 2201.59 (2163.37 to 2206.72) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 190.3 (130.2 to 190.8) | 31.8% | 525.53 (524.15 to 768.17) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 779.0 (778.8 to 779.2) | 0.1% | 12836.45 (12833.51 to 12840.70) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1248.0 (1247.0 to 1248.0) | 0.1% | 8013.38 (8009.92 to 8019.46) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 77677.5 (77633.0 to 77844.0) | 0.3% | 12873.74 (12846.14 to 12881.12) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 116661.0 (116646.0 to 116772.0) | 0.1% | 8571.85 (8563.67 to 8572.95) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 45.7 (45.5 to 46.3) | 1.6% | 2186.23 (2161.67 to 2197.27) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 190.7 (130.4 to 191.1) | 31.8% | 524.61 (523.42 to 767.01) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 779.0 (778.7 to 779.3) | 0.1% | 12836.88 (12832.37 to 12842.13) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1248.0 (1247.0 to 1253.0) | 0.5% | 8013.28 (7978.89 to 8018.97) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 488867.5 (486777.0 to 492330.0) | 1.1% | 1250.80 (1242.01 to 1256.18) | 985370 (985370 to 985371) | 126 (126 to 126) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1244673.0 (1241741.0 to 1260639.0) | 1.5% | 491.27 (485.05 to 492.44) | 713152 (713150 to 779942) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 876241.5 (870260.0 to 882227.0) | 1.4% | 696.18 (691.43 to 700.94) | 3252174 (3252172 to 3252176) | 24 (24 to 24) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1123802.0 (1120999.0 to 1125228.0) | 0.4% | 542.79 (542.11 to 544.16) | 675918 (675918 to 675919) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 446523.0 (444664.0 to 449846.0) | 1.2% | 1369.42 (1359.30 to 1375.15) | 985282 (985281 to 985282) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1211206.0 (1209172.0 to 1221416.0) | 1.0% | 504.85 (500.63 to 505.70) | 712824 (712822 to 777157) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 831881.5 (826604.0 to 835466.0) | 1.1% | 733.27 (730.13 to 737.96) | 3252078 (3252077 to 3252083) | 22 (22 to 22) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1080561.0 (1079811.0 to 1083468.0) | 0.3% | 564.52 (563.00 to 564.91) | 675589 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetA-small/mode=discard-8` | 6 | 394392.0 (393543.0 to 397485.0) | 1.0% | 1550.43 (1538.37 to 1553.78) | 319592 (319592 to 319593) | 18 (18 to 18) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 638691.5 (637603.0 to 639923.0) | 0.4% | 957.39 (955.55 to 959.03) | 69577 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetB-small/mode=discard-8` | 6 | 485687.5 (483199.0 to 489864.0) | 1.4% | 1255.95 (1245.24 to 1262.42) | 2039727 (2039726 to 2039728) | 20 (20 to 20) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 470051.0 (469826.0 to 470976.0) | 0.2% | 1297.73 (1295.18 to 1298.35) | 69577 (69577 to 69577) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 77.5 (77.1 to 77.7) | 0.7% | 1290.55 (1287.65 to 1296.80) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 675.0 (674.2 to 676.9) | 0.4% | 148.16 (147.73 to 148.33) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5606.0 (5596.0 to 5616.0) | 0.4% | 1783.79 (1780.53 to 1787.06) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25097.0 (25080.0 to 25293.0) | 0.8% | 398.46 (395.37 to 398.73) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 525863.0 (522623.0 to 542089.0) | 3.7% | 1901.65 (1844.72 to 1913.43) | 1007619 (1007618 to 1007621) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 850016.5 (840967.0 to 904673.0) | 7.5% | 1176.45 (1105.37 to 1189.11) | 2017187 (2017184 to 2017190) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 75.7 (75.6 to 77.5) | 2.6% | 1321.66 (1289.62 to 1323.18) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 719.6 (713.3 to 723.6) | 1.4% | 138.96 (138.20 to 140.20) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5625.0 (5607.0 to 5635.0) | 0.5% | 1777.76 (1774.54 to 1783.61) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25265.5 (25241.0 to 25327.0) | 0.3% | 395.79 (394.84 to 396.18) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 232.9 (232.3 to 235.5) | 1.4% | 429.31 (424.63 to 430.39) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22161.5 (22141.0 to 22194.0) | 0.2% | 451.24 (450.58 to 451.64) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 767225.5 (764096.0 to 772019.0) | 1.0% | 1303.39 (1295.31 to 1308.74) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 237.2 (235.7 to 238.8) | 1.3% | 421.48 (418.78 to 424.34) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22385.0 (22375.0 to 22399.0) | 0.1% | 446.73 (446.45 to 446.92) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 468.3 (465.1 to 470.7) | 1.2% | 213.55 (212.47 to 215.02) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2945.5 (2938.0 to 2973.0) | 1.2% | 33.95 (33.63 to 34.03) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 33526.0 (33290.0 to 33885.0) | 1.8% | 298.27 (295.12 to 300.39) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 558768.0 (558210.0 to 559107.0) | 0.2% | 17.90 (17.89 to 17.91) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3220533.0 (3216525.0 to 3224505.0) | 0.2% | 310.50 (310.13 to 310.89) | 2015234 (2015232 to 2015237) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 55824375.0 (55792838.0 to 55851463.0) | 0.1% | 17.91 (17.90 to 17.92) | 2015712 (2015712 to 2015712) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1301.5 (1299.0 to 1308.0) | 0.7% | 76.86 (76.47 to 76.96) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 3002.0 (2981.0 to 3037.0) | 1.9% | 33.31 (32.92 to 33.54) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 306036.0 (305567.0 to 307306.0) | 0.6% | 32.67 (32.54 to 32.73) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 613694.5 (611898.0 to 615909.0) | 0.7% | 16.30 (16.24 to 16.34) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 753.9 (731.3 to 757.8) | 3.5% | 132.65 (131.96 to 136.74) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 361.8 (360.7 to 363.5) | 0.8% | 276.42 (275.09 to 277.22) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5355.0 (5344.0 to 5372.0) | 0.5% | 1867.53 (1861.61 to 1871.31) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 83625.0 (82966.0 to 83816.0) | 1.0% | 119.59 (119.31 to 120.53) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 450779.0 (450197.0 to 451349.0) | 0.3% | 2218.39 (2215.58 to 2221.25) | 335872 (335872 to 335873) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8385196.0 (8378398.0 to 8399529.0) | 0.3% | 119.25 (119.05 to 119.35) | 335952 (335952 to 335955) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 909.2 (895.7 to 931.4) | 3.9% | 109.98 (107.37 to 111.64) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 379.8 (377.9 to 383.3) | 1.4% | 263.27 (260.92 to 264.60) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 34119.5 (33589.0 to 35167.0) | 4.6% | 293.11 (284.36 to 297.72) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 96422.0 (95765.0 to 96752.0) | 1.0% | 103.71 (103.36 to 104.42) | 3536 (3536 to 3536) | 2 (2 to 2) |
