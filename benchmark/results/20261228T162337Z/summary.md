# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 71.3 (70.7 to 72.3) | 2.2% | 1403.24 (1383.40 to 1414.15) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 445.2 (441.2 to 446.9) | 1.3% | 224.62 (223.78 to 226.65) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 4818.5 (4796.0 to 4885.0) | 1.8% | 2075.26 (2047.17 to 2084.85) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 21997.5 (21927.0 to 22200.0) | 1.2% | 454.59 (450.46 to 456.05) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 435223.0 (434148.0 to 436365.0) | 0.5% | 2297.68 (2291.66 to 2303.36) | 1007617 (1007616 to 1007617) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 619693.0 (617204.0 to 663410.0) | 7.5% | 1613.70 (1507.36 to 1620.21) | 1009010 (1009009 to 1009051) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 70.1 (69.8 to 70.5) | 0.9% | 1426.88 (1419.38 to 1432.57) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 472.6 (470.4 to 477.0) | 1.4% | 211.61 (209.63 to 212.60) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 4890.5 (4822.0 to 4948.0) | 2.6% | 2044.82 (2020.90 to 2073.94) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22224.0 (22166.0 to 22719.0) | 2.5% | 449.96 (440.15 to 451.14) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 218.8 (215.5 to 219.6) | 1.9% | 457.15 (455.44 to 463.98) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20851.5 (20631.0 to 21293.0) | 3.2% | 479.62 (469.63 to 484.70) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 526586.5 (520538.0 to 535049.0) | 2.8% | 1899.03 (1868.99 to 1921.09) | 832 (832 to 833) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 216.2 (214.8 to 219.9) | 2.4% | 462.44 (454.77 to 465.59) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20690.0 (20609.0 to 20745.0) | 0.7% | 483.33 (482.04 to 485.22) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.4 (26.2 to 26.7) | 1.8% | 3781.97 (3751.63 to 3818.85) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 66.3 (65.4 to 66.5) | 1.7% | 1508.03 (1503.48 to 1529.95) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2372.0 (2369.0 to 2397.0) | 1.2% | 4216.10 (4171.91 to 4220.61) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4699.5 (4692.0 to 4738.0) | 1.0% | 2127.95 (2110.53 to 2131.34) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241139.0 (241063.0 to 241564.0) | 0.2% | 4146.98 (4139.70 to 4148.30) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 241232.0 (240432.0 to 241956.0) | 0.6% | 4145.39 (4132.99 to 4159.19) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.2 (26.2 to 26.2) | 0.2% | 3817.08 (3813.14 to 3819.77) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 65.7 (65.4 to 66.1) | 1.0% | 1522.96 (1513.81 to 1529.29) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2370.5 (2370.0 to 2375.0) | 0.2% | 4218.41 (4211.40 to 4219.48) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4693.5 (4692.0 to 4706.0) | 0.3% | 2130.73 (2124.78 to 2131.48) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.0 (25.9 to 26.1) | 0.7% | 3849.47 (3831.80 to 3856.14) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 65.9 (65.6 to 66.1) | 0.7% | 1516.51 (1513.04 to 1524.16) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2370.5 (2369.0 to 2375.0) | 0.3% | 4218.65 (4211.22 to 4220.87) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4694.5 (4690.0 to 4700.0) | 0.2% | 2130.16 (2127.80 to 2132.03) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241152.5 (240925.0 to 246255.0) | 2.2% | 4146.76 (4060.84 to 4150.68) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240563.0 (239960.0 to 241788.0) | 0.8% | 4156.91 (4135.86 to 4167.37) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 25.9 (25.9 to 25.9) | 0.2% | 3859.75 (3853.25 to 3861.96) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 66.1 (65.9 to 66.2) | 0.4% | 1512.93 (1510.89 to 1517.33) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2371.0 (2369.0 to 2398.0) | 1.2% | 4217.35 (4170.77 to 4220.34) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4699.0 (4694.0 to 4704.0) | 0.2% | 2128.20 (2125.64 to 2130.34) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 46.2 (45.4 to 46.6) | 2.5% | 2162.68 (2146.02 to 2200.49) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 190.7 (130.5 to 191.8) | 32.2% | 524.48 (521.42 to 766.24) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 779.2 (778.8 to 819.5) | 5.2% | 12832.95 (12203.03 to 12841.08) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1249.5 (1247.0 to 1261.0) | 1.1% | 8004.28 (7932.64 to 8020.06) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 77704.0 (77647.0 to 78111.0) | 0.6% | 12869.30 (12802.27 to 12878.79) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 116706.5 (116635.0 to 116745.0) | 0.1% | 8568.49 (8565.65 to 8573.76) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 46.2 (46.0 to 46.3) | 0.7% | 2163.72 (2157.97 to 2173.30) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 190.6 (130.7 to 191.1) | 31.7% | 524.71 (523.41 to 765.13) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 779.7 (778.8 to 780.4) | 0.2% | 12827.03 (12814.04 to 12839.58) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1248.0 (1247.0 to 1251.0) | 0.3% | 8011.51 (7994.59 to 8016.20) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 445865.5 (441256.0 to 447872.0) | 1.5% | 1371.44 (1365.30 to 1385.77) | 970315 (970314 to 970316) | 125 (125 to 125) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1168330.5 (1166075.0 to 1175829.0) | 0.8% | 523.38 (520.04 to 524.39) | 713151 (713150 to 713153) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 840835.5 (836609.0 to 848670.0) | 1.4% | 725.47 (718.77 to 729.13) | 3252129 (3252128 to 3252134) | 24 (24 to 24) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1127598.0 (1124930.0 to 1143289.0) | 1.6% | 540.97 (533.55 to 542.25) | 675918 (675918 to 675919) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 397921.5 (396017.0 to 399622.0) | 0.9% | 1536.69 (1530.14 to 1544.07) | 970226 (970225 to 970226) | 123 (123 to 123) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1132949.0 (1130205.0 to 1141807.0) | 1.0% | 539.72 (535.54 to 541.03) | 712824 (712822 to 773434) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 773403.5 (768761.0 to 778916.0) | 1.3% | 788.72 (783.14 to 793.48) | 3252040 (3252037 to 3252042) | 22 (22 to 22) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1079966.0 (1078567.0 to 1080761.0) | 0.2% | 564.83 (564.42 to 565.56) | 675590 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetA-small/mode=discard-8` | 6 | 397056.0 (395492.0 to 413780.0) | 4.6% | 1540.03 (1477.79 to 1546.12) | 319592 (319592 to 319593) | 18 (18 to 18) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 564787.5 (561365.0 to 570300.0) | 1.6% | 1082.66 (1072.20 to 1089.27) | 69578 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetB-small/mode=discard-8` | 6 | 485381.5 (482696.0 to 491362.0) | 1.8% | 1256.75 (1241.44 to 1263.73) | 2039725 (2039723 to 2039727) | 20 (20 to 20) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 471184.0 (469207.0 to 471957.0) | 0.6% | 1294.61 (1292.49 to 1300.06) | 69577 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 77.3 (76.7 to 78.2) | 2.0% | 1293.33 (1278.11 to 1303.94) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 675.3 (671.4 to 680.6) | 1.4% | 148.07 (146.93 to 148.94) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5602.5 (5592.0 to 5620.0) | 0.5% | 1784.87 (1779.39 to 1788.35) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25056.5 (25004.0 to 25157.0) | 0.6% | 399.11 (397.50 to 399.94) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 523975.5 (523150.0 to 525355.0) | 0.4% | 1908.48 (1903.47 to 1911.50) | 1007620 (1007618 to 1007621) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 859942.0 (836751.0 to 869913.0) | 3.9% | 1162.89 (1149.54 to 1195.10) | 2017189 (2017187 to 2017195) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 76.3 (76.1 to 76.8) | 0.9% | 1311.16 (1302.18 to 1314.00) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 723.4 (721.3 to 728.1) | 0.9% | 138.24 (137.34 to 138.64) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5661.5 (5637.0 to 5666.0) | 0.5% | 1766.25 (1765.04 to 1773.89) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25212.5 (25134.0 to 25275.0) | 0.6% | 396.62 (395.65 to 397.87) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 234.2 (233.2 to 235.3) | 0.9% | 427.09 (425.03 to 428.84) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22257.5 (22251.0 to 22317.0) | 0.3% | 449.29 (448.09 to 449.41) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 759095.5 (755726.0 to 762676.0) | 0.9% | 1317.36 (1311.17 to 1323.23) | 832 (832 to 833) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 236.1 (234.8 to 237.9) | 1.3% | 423.56 (420.42 to 425.88) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22273.5 (22268.0 to 22849.0) | 2.6% | 448.96 (437.66 to 449.07) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 461.1 (459.4 to 464.1) | 1.0% | 216.86 (215.49 to 217.65) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2992.0 (2971.0 to 3004.0) | 1.1% | 33.42 (33.29 to 33.66) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 32667.0 (32321.0 to 32936.0) | 1.9% | 306.12 (303.62 to 309.40) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 561539.0 (560814.0 to 569225.0) | 1.5% | 17.80 (17.57 to 17.83) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3140102.0 (3132446.0 to 3170941.0) | 1.2% | 318.46 (315.36 to 319.24) | 2015233 (2015232 to 2015234) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 55801664.0 (55784301.0 to 55855718.0) | 0.1% | 17.92 (17.90 to 17.93) | 2015712 (2015712 to 2015712) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1300.0 (1297.0 to 1302.0) | 0.4% | 76.92 (76.81 to 77.10) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 3004.0 (2991.0 to 3033.0) | 1.4% | 33.29 (32.98 to 33.43) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 305139.5 (304650.0 to 306056.0) | 0.5% | 32.77 (32.67 to 32.82) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 613387.0 (612146.0 to 615143.0) | 0.5% | 16.30 (16.26 to 16.34) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 757.5 (723.6 to 761.8) | 5.0% | 132.01 (131.27 to 138.19) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 361.1 (359.0 to 362.8) | 1.1% | 276.88 (275.64 to 278.59) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5359.5 (5345.0 to 5408.0) | 1.2% | 1865.79 (1849.10 to 1870.90) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 83584.5 (83214.0 to 83743.0) | 0.6% | 119.64 (119.41 to 120.17) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 456438.0 (452736.0 to 460123.0) | 1.6% | 2190.88 (2173.33 to 2208.79) | 335872 (335872 to 335872) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8473296.5 (8369682.0 to 8653675.0) | 3.4% | 118.02 (115.56 to 119.48) | 335952 (335952 to 335953) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 938.5 (929.3 to 985.6) | 6.0% | 106.55 (101.46 to 107.61) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 379.4 (377.6 to 439.1) | 16.2% | 263.55 (227.75 to 264.85) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 29602.5 (27226.0 to 30365.0) | 10.6% | 337.84 (329.32 to 367.30) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 96689.0 (95501.0 to 97239.0) | 1.8% | 103.42 (102.84 to 104.71) | 3536 (3536 to 3536) | 2 (2 to 2) |
