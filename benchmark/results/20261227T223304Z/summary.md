# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 835.9 (811.6 to 841.0) | 3.5% | 119.63 (118.91 to 123.21) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 465.6 (443.5 to 472.6) | 6.2% | 214.75 (211.60 to 225.47) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 79112.5 (78719.0 to 79230.0) | 0.6% | 126.41 (126.21 to 127.03) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 22150.5 (21972.0 to 22638.0) | 3.0% | 451.46 (441.73 to 455.13) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 7916726.0 (7811384.0 to 7987334.0) | 2.2% | 126.31 (125.20 to 128.02) | 2015234 (2015232 to 2015237) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 658077.0 (633392.0 to 682619.0) | 7.5% | 1520.14 (1464.95 to 1578.80) | 1009009 (1009008 to 1009076) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1008.0 (999.6 to 1144.0) | 14.3% | 99.23 (87.41 to 100.04) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 499.0 (484.1 to 513.6) | 5.9% | 200.44 (194.70 to 206.56) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 95036.0 (94248.0 to 95762.0) | 1.6% | 105.22 (104.43 to 106.10) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22701.5 (22373.0 to 22813.0) | 1.9% | 440.50 (438.35 to 446.96) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 217.1 (216.1 to 217.6) | 0.7% | 460.54 (459.57 to 462.73) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20970.5 (20840.0 to 23963.0) | 14.9% | 476.87 (417.30 to 479.84) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 586915.0 (549443.0 to 619149.0) | 11.9% | 1703.87 (1615.12 to 1820.03) | 834 (832 to 837) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 216.2 (215.2 to 245.8) | 14.2% | 462.56 (406.80 to 464.79) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20634.5 (20503.0 to 20794.0) | 1.4% | 484.63 (480.91 to 487.73) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 389.5 (387.3 to 394.7) | 1.9% | 256.76 (253.39 to 258.19) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 70.1 (69.0 to 73.8) | 6.9% | 1425.99 (1354.56 to 1450.22) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 37827.0 (37687.0 to 38450.0) | 2.0% | 264.36 (260.07 to 265.34) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4791.0 (4771.0 to 4827.0) | 1.2% | 2087.32 (2071.66 to 2096.09) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3766942.0 (3763887.0 to 3772515.0) | 0.2% | 265.47 (265.08 to 265.68) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 246470.0 (245446.0 to 250610.0) | 2.1% | 4057.30 (3990.27 to 4074.21) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 391.1 (390.6 to 393.7) | 0.8% | 255.64 (253.99 to 256.03) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 69.7 (69.0 to 70.3) | 1.9% | 1435.73 (1421.51 to 1449.35) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 37985.5 (37855.0 to 38047.0) | 0.5% | 263.26 (262.83 to 264.17) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4795.0 (4788.0 to 4889.0) | 2.1% | 2085.60 (2045.21 to 2088.35) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 403.2 (400.0 to 407.2) | 1.8% | 247.99 (245.55 to 250.02) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 70.8 (69.8 to 83.3) | 19.1% | 1412.64 (1200.28 to 1432.43) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 38114.5 (37952.0 to 38609.0) | 1.7% | 262.37 (259.00 to 263.49) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4764.5 (4755.0 to 4767.0) | 0.3% | 2098.95 (2097.77 to 2102.86) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3798147.0 (3784094.0 to 3810042.0) | 0.7% | 263.28 (262.46 to 264.26) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 247208.5 (244936.0 to 248632.0) | 1.5% | 4045.18 (4022.01 to 4082.69) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 447.4 (443.1 to 450.8) | 1.7% | 223.51 (221.82 to 225.66) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 70.7 (69.6 to 107.1) | 53.0% | 1414.86 (933.29 to 1436.50) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 87221.5 (85731.0 to 92403.0) | 7.6% | 114.65 (108.22 to 116.64) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4782.5 (4749.0 to 5519.0) | 16.1% | 2090.86 (1811.87 to 2105.93) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 146.1 (145.3 to 146.8) | 1.0% | 684.43 (681.15 to 688.35) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 194.8 (191.8 to 195.3) | 1.8% | 513.39 (511.91 to 521.31) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 14030.5 (13940.0 to 14187.0) | 1.8% | 712.75 (704.89 to 717.37) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1258.5 (1248.0 to 1282.0) | 2.7% | 7946.58 (7803.08 to 8011.25) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 1406937.0 (1376635.0 to 1530574.0) | 10.9% | 710.76 (653.35 to 726.41) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 117152.5 (116693.0 to 118033.0) | 1.1% | 8535.88 (8472.18 to 8569.48) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 146.0 (145.2 to 148.0) | 1.9% | 684.89 (675.83 to 688.51) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 191.1 (190.2 to 191.6) | 0.7% | 523.29 (521.84 to 525.83) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 13904.5 (13793.0 to 14858.0) | 7.7% | 719.23 (673.04 to 725.00) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1303.0 (1263.0 to 1701.0) | 33.6% | 7674.17 (5878.39 to 7916.25) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 13221198.0 (12640267.0 to 14158008.0) | 11.5% | 46.25 (43.19 to 48.38) | 23543814 (23543797 to 23543820) | 12531 (12531 to 12531) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1271758.5 (1250551.0 to 1414743.0) | 12.9% | 480.81 (432.22 to 488.97) | 713149 (713147 to 713151) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 13314437.5 (13119540.0 to 13507539.0) | 2.9% | 45.81 (45.16 to 46.50) | 30349986 (30349972 to 30349992) | 10182 (10182 to 10182) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1158414.0 (1133008.0 to 1190144.0) | 4.9% | 526.58 (512.54 to 538.39) | 675917 (675916 to 675919) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 12528783.5 (12465807.0 to 12753690.0) | 2.3% | 48.80 (47.95 to 49.05) | 23543712 (23543701 to 23543719) | 12529 (12529 to 12529) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1192653.0 (1171412.0 to 1209523.0) | 3.2% | 512.70 (505.55 to 522.00) | 712822 (712819 to 777023) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 12831712.0 (12675234.0 to 12983147.0) | 2.4% | 47.54 (46.98 to 48.13) | 30349872 (30349867 to 30349895) | 10180 (10180 to 10180) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1090503.0 (1084372.0 to 1123017.0) | 3.5% | 559.38 (543.18 to 562.54) | 675590 (675589 to 732785) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 585050.5 (571171.0 to 599835.0) | 4.9% | 1045.22 (1019.41 to 1070.57) | 69578 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 503064.0 (482963.0 to 568706.0) | 17.0% | 1212.62 (1072.61 to 1263.03) | 69578 (69577 to 69579) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 925.5 (893.9 to 972.5) | 8.5% | 108.09 (102.83 to 111.87) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 703.0 (678.7 to 826.1) | 21.0% | 142.27 (121.05 to 147.34) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 83753.0 (83566.0 to 83907.0) | 0.4% | 119.39 (119.18 to 119.67) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 24872.0 (24794.0 to 25099.0) | 1.2% | 402.06 (398.42 to 403.32) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 8250411.0 (8238214.0 to 8309297.0) | 0.9% | 121.20 (120.35 to 121.39) | 4030466 (4030464 to 4030467) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 851738.5 (839215.0 to 863661.0) | 2.9% | 1174.07 (1157.86 to 1191.59) | 2017185 (2017184 to 2017186) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1077.5 (1072.0 to 1084.0) | 1.1% | 92.81 (92.29 to 93.29) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 698.6 (695.1 to 737.3) | 6.0% | 143.14 (135.63 to 143.87) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 100535.0 (100032.0 to 100887.0) | 0.9% | 99.47 (99.12 to 99.97) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25167.0 (24605.0 to 30341.0) | 22.8% | 397.35 (329.58 to 406.42) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 237.9 (236.9 to 241.1) | 1.8% | 420.26 (414.77 to 422.13) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22763.0 (22389.0 to 23163.0) | 3.4% | 439.31 (431.72 to 446.65) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 786235.0 (758172.0 to 892594.0) | 17.1% | 1271.89 (1120.33 to 1318.96) | 832 (832 to 833) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 242.7 (240.1 to 245.6) | 2.3% | 411.96 (407.13 to 416.48) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 23117.0 (22894.0 to 24448.0) | 6.7% | 432.58 (409.03 to 436.79) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 4168.0 (4061.0 to 4252.0) | 4.6% | 23.99 (23.52 to 24.62) | 3475 (3475 to 3475) | 200 (200 to 200) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 379.1 (374.4 to 387.7) | 3.5% | 263.74 (257.92 to 267.11) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 403269.5 (400895.0 to 424140.0) | 5.8% | 24.80 (23.58 to 24.94) | 348212 (348211 to 348212) | 20000 (20000 to 20000) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 84573.0 (83896.0 to 85464.0) | 1.9% | 118.24 (117.01 to 119.19) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 41068857.0 (40087042.0 to 42803987.0) | 6.6% | 24.35 (23.36 to 24.95) | 34805129 (34805108 to 34805191) | 2000000 (2000000 to 2000000) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8680728.5 (8569304.0 to 10361434.0) | 20.6% | 115.19 (96.51 to 116.70) | 335952 (335952 to 335952) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 20176.0 (20093.0 to 23873.0) | 18.7% | 4.96 (4.19 to 4.98) | 14936 (14936 to 14936) | 473 (473 to 473) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 398.2 (396.0 to 421.2) | 6.3% | 251.10 (237.44 to 252.56) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 2569706.0 (2558915.0 to 2577988.0) | 0.7% | 3.89 (3.88 to 3.91) | 1884230 (1884228 to 1884232) | 55829 (55829 to 55829) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 98786.5 (98228.0 to 101944.0) | 3.8% | 101.23 (98.09 to 101.80) | 3536 (3536 to 3536) | 2 (2 to 2) |
