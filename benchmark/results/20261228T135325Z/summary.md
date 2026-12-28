# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 75.7 (74.8 to 76.6) | 2.4% | 1321.43 (1305.75 to 1337.34) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 475.0 (472.4 to 479.4) | 1.5% | 210.55 (208.60 to 211.68) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5020.5 (4939.0 to 5052.0) | 2.3% | 1991.77 (1979.34 to 2024.85) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 22803.0 (22755.0 to 22901.0) | 0.6% | 438.53 (436.66 to 439.46) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 461618.5 (458279.0 to 463387.0) | 1.1% | 2166.30 (2158.02 to 2182.08) | 1007618 (1007617 to 1007618) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 632132.5 (624767.0 to 633712.0) | 1.4% | 1581.95 (1578.00 to 1600.60) | 1009010 (1009008 to 1009067) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 74.2 (73.8 to 77.5) | 5.0% | 1348.55 (1290.89 to 1355.53) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 505.8 (501.3 to 515.4) | 2.8% | 197.71 (194.01 to 199.49) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5114.5 (5086.0 to 5151.0) | 1.3% | 1955.14 (1941.41 to 1966.25) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22934.0 (22878.0 to 23032.0) | 0.7% | 436.03 (434.17 to 437.10) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 223.1 (220.9 to 223.9) | 1.3% | 448.32 (446.64 to 452.59) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 21249.0 (21127.0 to 21336.0) | 1.0% | 470.61 (468.70 to 473.33) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 554767.5 (543505.0 to 563501.0) | 3.6% | 1802.57 (1774.62 to 1839.91) | 832 (832 to 837) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 220.9 (219.8 to 221.8) | 0.9% | 452.75 (450.95 to 455.05) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 21194.0 (21015.0 to 21279.0) | 1.2% | 471.84 (469.95 to 475.86) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.8 (26.6 to 26.8) | 1.0% | 3735.57 (3725.63 to 3763.54) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 86.6 (86.4 to 87.3) | 1.1% | 1154.88 (1145.37 to 1157.42) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2459.5 (2441.0 to 2473.0) | 1.3% | 4065.49 (4043.76 to 4096.94) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6489.5 (6466.0 to 6522.0) | 0.9% | 1541.05 (1533.32 to 1546.44) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 251952.5 (251203.0 to 254388.0) | 1.3% | 3969.01 (3931.00 to 3980.85) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 252506.5 (245415.0 to 258853.0) | 5.3% | 3960.63 (3863.19 to 4074.73) | 872 (872 to 873) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 27.4 (27.3 to 27.4) | 0.3% | 3656.14 (3649.85 to 3661.86) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 86.9 (86.5 to 90.1) | 4.2% | 1150.31 (1109.76 to 1156.12) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2456.5 (2453.0 to 2460.0) | 0.3% | 4070.86 (4065.22 to 4076.01) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6493.5 (6467.0 to 6535.0) | 1.0% | 1540.06 (1530.19 to 1546.26) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 27.1 (26.9 to 31.6) | 17.3% | 3696.48 (3166.36 to 3716.03) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 87.4 (87.0 to 87.6) | 0.7% | 1144.65 (1141.01 to 1149.38) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2437.0 (2421.0 to 2466.0) | 1.8% | 4103.64 (4055.00 to 4131.00) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6399.5 (6375.0 to 6523.0) | 2.3% | 1562.68 (1533.13 to 1568.60) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 247208.0 (246778.0 to 247747.0) | 0.4% | 4045.18 (4036.38 to 4052.22) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 243442.0 (242485.0 to 245720.0) | 1.3% | 4107.81 (4069.67 to 4123.97) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.5 (26.4 to 27.2) | 2.9% | 3769.85 (3676.29 to 3784.93) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 87.4 (86.9 to 92.8) | 6.7% | 1143.59 (1078.04 to 1150.41) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2445.0 (2431.0 to 2803.0) | 15.2% | 4089.62 (3567.98 to 4113.38) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6418.5 (6411.0 to 6448.0) | 0.6% | 1558.09 (1550.79 to 1559.72) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 46.5 (46.0 to 46.6) | 1.1% | 2151.12 (2146.87 to 2171.77) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 197.8 (135.7 to 198.7) | 31.9% | 505.62 (503.35 to 736.72) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 795.2 (793.4 to 797.1) | 0.5% | 12576.03 (12544.86 to 12603.58) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1280.0 (1278.0 to 1282.0) | 0.3% | 7811.34 (7801.21 to 7824.15) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 79646.5 (79584.0 to 79781.0) | 0.2% | 12555.49 (12534.25 to 12565.35) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 119300.0 (118931.0 to 119551.0) | 0.5% | 8382.24 (8364.60 to 8408.24) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 45.9 (45.6 to 46.2) | 1.2% | 2178.39 (2166.04 to 2190.84) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 197.3 (135.1 to 199.0) | 32.4% | 506.82 (502.54 to 739.95) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 792.3 (791.2 to 792.8) | 0.2% | 12621.03 (12612.92 to 12639.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1276.0 (1274.0 to 1280.0) | 0.5% | 7836.59 (7814.16 to 7851.98) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 470114.5 (467721.0 to 471795.0) | 0.9% | 1300.70 (1296.07 to 1307.36) | 985371 (985371 to 985371) | 126 (126 to 126) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1308103.0 (1301073.0 to 1312748.0) | 0.9% | 467.45 (465.80 to 469.98) | 747644 (713151 to 850519) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 895369.5 (874355.0 to 902252.0) | 3.1% | 681.28 (676.08 to 697.66) | 3252176 (3252171 to 3252177) | 24 (24 to 24) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1163445.5 (1152514.0 to 1170824.0) | 1.6% | 524.31 (521.00 to 529.28) | 675919 (675916 to 737601) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 439419.0 (429982.0 to 509456.0) | 18.1% | 1392.06 (1200.26 to 1422.10) | 985282 (985281 to 985283) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1263253.0 (1254871.0 to 1468056.0) | 16.9% | 484.06 (416.52 to 487.28) | 712824 (712822 to 780329) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 800460.0 (788415.0 to 812326.0) | 3.0% | 762.08 (750.93 to 773.70) | 3252084 (3252082 to 3252086) | 22 (22 to 22) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1086324.0 (1086052.0 to 1087959.0) | 0.2% | 561.52 (560.68 to 561.67) | 675589 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetA-small/mode=discard-8` | 6 | 408085.5 (406981.0 to 408863.0) | 0.5% | 1498.41 (1495.56 to 1502.47) | 319592 (319592 to 319593) | 18 (18 to 18) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 655804.0 (646410.0 to 679142.0) | 5.0% | 932.42 (900.37 to 945.96) | 69577 (69577 to 69577) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetB-small/mode=discard-8` | 6 | 496315.0 (490181.0 to 507431.0) | 3.5% | 1229.07 (1202.13 to 1244.43) | 2039726 (2039725 to 2039726) | 20 (20 to 20) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 474322.5 (473302.0 to 476042.0) | 0.6% | 1286.04 (1281.40 to 1288.81) | 69577 (69577 to 69577) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 77.9 (77.5 to 78.4) | 1.0% | 1284.18 (1276.13 to 1289.49) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 684.5 (680.4 to 707.3) | 3.9% | 146.08 (141.39 to 146.97) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5656.5 (5631.0 to 5682.0) | 0.9% | 1767.88 (1760.05 to 1775.80) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25633.5 (25374.0 to 25750.0) | 1.5% | 390.12 (388.35 to 394.10) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 536338.0 (535426.0 to 538332.0) | 0.5% | 1864.50 (1857.59 to 1867.67) | 1007618 (1007618 to 1007619) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 860651.5 (836899.0 to 924138.0) | 10.1% | 1161.93 (1082.09 to 1194.89) | 2017187 (2017185 to 2017191) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 76.8 (76.4 to 77.0) | 0.7% | 1302.10 (1299.51 to 1308.99) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 722.5 (720.4 to 727.0) | 0.9% | 138.41 (137.55 to 138.80) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5658.0 (5641.0 to 5733.0) | 1.6% | 1767.39 (1744.33 to 1772.58) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25590.5 (25486.0 to 25881.0) | 1.5% | 390.77 (386.39 to 392.38) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 238.7 (238.1 to 239.5) | 0.6% | 418.90 (417.52 to 419.95) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22559.5 (22480.0 to 22813.0) | 1.5% | 443.27 (438.35 to 444.84) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 754758.0 (752591.0 to 758249.0) | 0.7% | 1324.93 (1318.83 to 1328.74) | 832 (832 to 833) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 236.8 (235.7 to 239.7) | 1.7% | 422.34 (417.11 to 424.25) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22439.0 (22340.0 to 22612.0) | 1.2% | 445.65 (442.24 to 447.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 469.6 (467.5 to 473.0) | 1.2% | 212.98 (211.43 to 213.90) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2973.0 (2964.0 to 2983.0) | 0.6% | 33.64 (33.52 to 33.74) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 35247.0 (34933.0 to 40158.0) | 14.8% | 283.72 (249.01 to 286.26) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 566213.0 (565335.0 to 566696.0) | 0.2% | 17.66 (17.65 to 17.69) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3266424.0 (3256823.0 to 3285968.0) | 0.9% | 306.14 (304.32 to 307.05) | 2015236 (2015235 to 2015239) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 56476773.5 (56439690.0 to 56657606.0) | 0.4% | 17.71 (17.65 to 17.72) | 2015712 (2015712 to 2015724) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1342.0 (1339.0 to 1342.0) | 0.2% | 74.54 (74.49 to 74.67) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 3197.0 (3177.0 to 3207.0) | 0.9% | 31.28 (31.18 to 31.48) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 309907.0 (309526.0 to 312200.0) | 0.9% | 32.27 (32.03 to 32.31) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 622334.0 (621644.0 to 623039.0) | 0.2% | 16.07 (16.05 to 16.09) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 764.6 (744.1 to 775.1) | 4.1% | 130.77 (129.01 to 134.39) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 378.0 (376.0 to 379.0) | 0.8% | 264.58 (263.85 to 265.96) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5460.0 (5443.0 to 5476.0) | 0.6% | 1831.42 (1826.08 to 1837.36) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 84788.0 (84602.0 to 84857.0) | 0.3% | 117.94 (117.84 to 118.20) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 457070.0 (456301.0 to 458216.0) | 0.4% | 2187.85 (2182.38 to 2191.54) | 335872 (335872 to 335873) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8468873.5 (8447624.0 to 8524275.0) | 0.9% | 118.08 (117.31 to 118.38) | 335953 (335952 to 335955) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 937.0 (915.7 to 959.5) | 4.7% | 106.73 (104.22 to 109.20) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 396.3 (395.6 to 396.8) | 0.3% | 252.32 (251.99 to 252.77) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 34470.5 (34303.0 to 35161.0) | 2.5% | 290.11 (284.41 to 291.52) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 97430.0 (97255.0 to 97900.0) | 0.7% | 102.63 (102.14 to 102.82) | 3536 (3536 to 3536) | 2 (2 to 2) |
