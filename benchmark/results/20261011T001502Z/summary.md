# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 788.2 (783.6 to 792.1) | 1.1% | 126.87 (126.24 to 127.62) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 499.4 (475.0 to 559.0) | 16.8% | 200.24 (178.89 to 210.54) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 76384.0 (75964.0 to 77351.0) | 1.8% | 130.92 (129.28 to 131.64) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 21565.0 (21395.0 to 21703.0) | 1.4% | 463.72 (460.76 to 467.40) | 11632 (11632 to 11632) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 7548987.5 (7409753.0 to 8207358.0) | 10.6% | 132.49 (121.84 to 134.96) | 2015232 (2015232 to 2015234) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 624873.5 (621304.0 to 644649.0) | 3.7% | 1600.33 (1551.23 to 1609.52) | 1009010 (1009009 to 1009012) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 779.3 (775.6 to 785.8) | 1.3% | 128.32 (127.26 to 128.92) | 224 (224 to 224) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 506.8 (496.4 to 513.8) | 3.4% | 197.31 (194.64 to 201.45) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 75041.0 (74633.0 to 76036.0) | 1.9% | 133.26 (131.52 to 133.99) | 20480 (20480 to 20480) | 2 (2 to 2) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22096.5 (21840.0 to 30503.0) | 39.2% | 452.56 (327.83 to 457.87) | 11760 (11760 to 11760) | 29 (29 to 29) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 216.1 (214.8 to 235.8) | 9.7% | 462.91 (424.13 to 465.64) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 18684.5 (17817.0 to 31848.0) | 75.1% | 535.34 (313.99 to 561.25) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 552118.5 (537111.0 to 576440.0) | 7.1% | 1811.26 (1734.79 to 1861.81) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 220.2 (218.6 to 240.4) | 9.9% | 454.10 (416.01 to 457.38) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 17904.0 (17714.0 to 18384.0) | 3.7% | 558.53 (543.96 to 564.54) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 366.7 (365.6 to 381.3) | 4.3% | 272.69 (262.24 to 273.53) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 77.3 (76.2 to 85.1) | 11.5% | 1294.31 (1175.29 to 1312.24) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 35832.5 (35182.0 to 51034.0) | 44.2% | 279.13 (195.95 to 284.23) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 7497910.0 (7378852.0 to 7945290.0) | 7.6% | 1.33 (1.26 to 1.36) | 1366099 (1366093 to 1369634) | 20007 (20007 to 20013) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3494429.0 (3485772.0 to 3572399.0) | 2.5% | 286.17 (279.92 to 286.88) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 771339937.5 (736497542.0 to 826199583.0) | 11.6% | 1.30 (1.21 to 1.36) | 136011088 (136011088 to 136011200) | 2000007 (2000007 to 2000008) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 404.9 (389.6 to 418.1) | 7.0% | 247.00 (239.18 to 256.68) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.4 (80.9 to 83.3) | 2.9% | 1214.20 (1201.11 to 1235.90) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 86894.5 (86050.0 to 87451.0) | 1.6% | 115.09 (114.35 to 116.21) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 7469970.5 (7416343.0 to 7533331.0) | 1.6% | 1.33 (1.33 to 1.35) | 1366090 (1366088 to 1366097) | 20007 (20007 to 20007) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 385.5 (384.1 to 387.4) | 0.9% | 259.35 (258.15 to 260.36) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 83.4 (81.8 to 89.4) | 9.2% | 1199.65 (1118.09 to 1222.44) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 36946.5 (36688.0 to 37268.0) | 1.6% | 270.68 (268.32 to 272.57) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 7551910.5 (7431806.0 to 8921184.0) | 19.7% | 1.33 (1.12 to 1.35) | 1366093 (1366091 to 1366094) | 20007 (20007 to 20007) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 3682862.5 (3670223.0 to 3892467.0) | 6.0% | 271.53 (256.91 to 272.46) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 776742458.5 (742600167.0 to 1007170041.0) | 34.1% | 1.29 (0.99 to 1.35) | 136011088 (136011088 to 136011200) | 2000007 (2000007 to 2000008) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 388.8 (387.6 to 394.6) | 1.8% | 257.19 (253.41 to 257.98) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 84.5 (82.4 to 87.1) | 5.5% | 1183.76 (1148.52 to 1213.60) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 36968.0 (36864.0 to 38451.0) | 4.3% | 270.50 (260.07 to 271.27) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 7673692.5 (7473991.0 to 7805001.0) | 4.3% | 1.31 (1.28 to 1.34) | 1366092 (1366089 to 1366098) | 20007 (20007 to 20007) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 156.7 (156.0 to 159.9) | 2.5% | 638.49 (625.37 to 641.12) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 209.4 (152.6 to 210.5) | 27.6% | 477.38 (474.99 to 655.18) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 13999.5 (13959.0 to 14370.0) | 2.9% | 714.30 (695.88 to 716.38) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1296.5 (1294.0 to 1303.0) | 0.7% | 7713.01 (7676.73 to 7728.94) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 1395611.0 (1378548.0 to 1418290.0) | 2.8% | 716.55 (705.07 to 725.40) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 119677.0 (118727.0 to 120451.0) | 1.4% | 8355.83 (8302.12 to 8422.65) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 157.2 (155.8 to 157.7) | 1.2% | 636.07 (634.16 to 641.83) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 208.5 (148.6 to 214.3) | 31.5% | 479.61 (466.71 to 672.88) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 14029.5 (13921.0 to 14188.0) | 1.9% | 712.80 (704.83 to 718.32) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1323.0 (1292.0 to 1389.0) | 7.3% | 7557.24 (7199.33 to 7740.50) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 14676485.0 (14603877.0 to 14758349.0) | 1.1% | 41.66 (41.43 to 41.87) | 23543792 (23543790 to 23543797) | 12531 (12531 to 12531) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 404888823.0 (403916792.0 to 407124896.0) | 0.8% | 1.51 (1.50 to 1.51) | 106881920 (106881792 to 106882016) | 1095695 (1095694 to 1095696) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 15727584.0 (15650721.0 to 16086562.0) | 2.8% | 38.78 (37.92 to 38.98) | 30349950 (30349946 to 30349965) | 10182 (10182 to 10182) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 453208479.5 (441001688.0 to 461068062.0) | 4.4% | 1.35 (1.32 to 1.38) | 113793524 (113793496 to 113793552) | 1199935 (1199935 to 1199935) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 14263703.5 (14232681.0 to 14487378.0) | 1.8% | 42.87 (42.21 to 42.96) | 23543698 (23543696 to 23543715) | 12529 (12529 to 12529) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 416463937.5 (402812104.0 to 419302042.0) | 4.0% | 1.46 (1.46 to 1.52) | 78569888 (78569864 to 78570264) | 1095689 (1095689 to 1095692) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 15783330.5 (15515428.0 to 16729696.0) | 7.7% | 38.65 (36.46 to 39.32) | 30349867 (30349858 to 30349878) | 10180 (10180 to 10180) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 449465312.5 (444387396.0 to 466952854.0) | 5.0% | 1.35 (1.31 to 1.37) | 85481632 (85481576 to 85481632) | 1199930 (1199930 to 1199930) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 416845052.5 (411752084.0 to 752955000.0) | 81.9% | 1.46 (0.81 to 1.49) | 106238228 (106238208 to 106238248) | 1095620 (1095620 to 1095620) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 452511177.0 (443037938.0 to 487203084.0) | 9.8% | 1.35 (1.25 to 1.38) | 113187176 (113187176 to 113187176) | 1199932 (1199932 to 1199932) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 902.0 (890.9 to 957.5) | 7.4% | 110.85 (104.44 to 112.24) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 804.9 (789.8 to 813.7) | 3.0% | 124.24 (122.90 to 126.62) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 86422.5 (85463.0 to 126682.0) | 47.7% | 115.72 (78.94 to 117.01) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 31387.0 (30026.0 to 32432.0) | 7.7% | 318.66 (308.33 to 333.04) | 22432 (22432 to 22432) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 8470977.5 (8352995.0 to 9103168.0) | 8.9% | 118.06 (109.85 to 119.72) | 4030464 (4030464 to 4030468) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 1082065.0 (1045674.0 to 1121048.0) | 7.0% | 924.16 (892.02 to 956.32) | 2017185 (2017184 to 2017186) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 906.0 (903.5 to 918.4) | 1.6% | 110.38 (108.88 to 110.68) | 448 (448 to 448) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 835.2 (827.6 to 839.8) | 1.5% | 119.72 (119.07 to 120.83) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 85703.0 (84820.0 to 86519.0) | 2.0% | 116.69 (115.58 to 117.90) | 40960 (40960 to 40960) | 4 (4 to 4) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 30731.5 (30065.0 to 31775.0) | 5.6% | 325.45 (314.71 to 332.61) | 22688 (22688 to 22688) | 40 (40 to 40) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 243.6 (242.5 to 243.9) | 0.6% | 410.57 (410.08 to 412.33) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 24374.0 (23976.0 to 24912.0) | 3.8% | 410.27 (401.42 to 417.08) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 824987.5 (817439.0 to 847650.0) | 3.7% | 1212.14 (1179.73 to 1223.33) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 250.8 (244.8 to 418.7) | 69.3% | 398.83 (238.81 to 408.46) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 24306.0 (24040.0 to 26515.0) | 10.2% | 411.42 (377.15 to 415.97) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 5198.0 (5172.0 to 5401.0) | 4.4% | 19.24 (18.52 to 19.34) | 3475 (3475 to 3475) | 200 (200 to 200) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 398.0 (394.3 to 413.4) | 4.8% | 251.28 (241.91 to 253.62) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 529991.0 (516783.0 to 600629.0) | 15.8% | 18.87 (16.65 to 19.35) | 348211 (348211 to 348211) | 20000 (20000 to 20000) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 85178.0 (84118.0 to 86278.0) | 2.5% | 117.41 (115.90 to 118.88) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 52136060.5 (51799279.0 to 53103558.0) | 2.5% | 19.19 (18.83 to 19.31) | 34805096 (34805080 to 34805121) | 2000000 (2000000 to 2000000) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8618371.0 (8476351.0 to 8667748.0) | 2.2% | 116.03 (115.37 to 117.98) | 335952 (335952 to 335953) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 23023.5 (22652.0 to 23347.0) | 3.0% | 4.34 (4.28 to 4.41) | 15112 (15112 to 15112) | 479 (479 to 479) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 413.5 (406.6 to 880.8) | 114.7% | 241.84 (113.53 to 245.95) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 2894266.5 (2867788.0 to 2924514.0) | 2.0% | 3.46 (3.42 to 3.49) | 1893994 (1893994 to 1893996) | 56162 (56162 to 56162) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 99340.5 (98709.0 to 105219.0) | 6.6% | 100.66 (95.04 to 101.31) | 3536 (3536 to 3536) | 2 (2 to 2) |
