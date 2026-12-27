# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 70.4 (70.2 to 71.3) | 1.5% | 1420.17 (1402.23 to 1424.08) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 442.2 (441.1 to 444.4) | 0.7% | 226.12 (225.02 to 226.72) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 4823.0 (4788.0 to 4842.0) | 1.1% | 2073.53 (2065.22 to 2088.77) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 21995.5 (21942.0 to 22049.0) | 0.5% | 454.64 (453.53 to 455.74) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 434718.5 (433861.0 to 438452.0) | 1.1% | 2300.34 (2280.75 to 2304.89) | 1007617 (1007616 to 1007618) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 617539.0 (612493.0 to 620276.0) | 1.3% | 1619.33 (1612.19 to 1632.67) | 1009009 (1009008 to 1009084) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 70.3 (70.0 to 70.9) | 1.2% | 1421.63 (1411.20 to 1427.82) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 471.3 (470.8 to 473.4) | 0.6% | 212.19 (211.23 to 212.41) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 4874.0 (4851.0 to 4907.0) | 1.1% | 2051.65 (2037.90 to 2061.44) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22168.0 (22120.0 to 22214.0) | 0.4% | 451.10 (450.16 to 452.09) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 217.0 (216.2 to 223.9) | 3.5% | 460.80 (446.58 to 462.55) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20854.0 (20743.0 to 21461.0) | 3.4% | 479.51 (465.96 to 482.09) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 530833.5 (522172.0 to 570697.0) | 9.1% | 1883.84 (1752.24 to 1915.08) | 832 (832 to 840) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 214.3 (214.1 to 215.2) | 0.5% | 466.64 (464.75 to 467.18) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20566.5 (20508.0 to 20628.0) | 0.6% | 486.23 (484.78 to 487.61) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.2 (26.2 to 26.3) | 0.2% | 3811.78 (3806.47 to 3814.26) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 82.3 (82.0 to 82.6) | 0.7% | 1214.79 (1211.25 to 1219.34) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2369.5 (2369.0 to 2373.0) | 0.2% | 4219.77 (4214.62 to 4221.35) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6251.5 (6247.0 to 6256.0) | 0.1% | 1599.72 (1598.50 to 1600.78) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241336.5 (241286.0 to 241682.0) | 0.2% | 4143.60 (4137.66 to 4144.47) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240427.0 (240286.0 to 241469.0) | 0.5% | 4159.26 (4141.31 to 4161.71) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.0 (26.0 to 26.0) | 0.1% | 3852.10 (3848.01 to 3852.64) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.1 (82.0 to 82.7) | 0.9% | 1218.14 (1209.01 to 1219.61) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2399.0 (2370.0 to 2408.0) | 1.6% | 4168.80 (4153.28 to 4219.47) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6244.5 (6243.0 to 6254.0) | 0.2% | 1601.41 (1599.06 to 1601.91) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 25.9 (25.9 to 25.9) | 0.1% | 3860.11 (3858.25 to 3862.02) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 82.3 (81.8 to 83.3) | 1.8% | 1215.24 (1200.38 to 1222.37) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2370.5 (2369.0 to 2372.0) | 0.1% | 4218.63 (4215.48 to 4220.61) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6244.0 (6240.0 to 6258.0) | 0.3% | 1601.61 (1597.85 to 1602.56) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241307.0 (241095.0 to 242282.0) | 0.5% | 4144.10 (4127.42 to 4147.74) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240665.5 (240421.0 to 254934.0) | 6.0% | 4155.15 (3922.58 to 4159.38) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.1 (26.1 to 26.1) | 0.2% | 3829.96 (3828.17 to 3834.28) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.0 (81.9 to 82.3) | 0.6% | 1218.90 (1214.51 to 1221.24) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2370.5 (2370.0 to 2373.0) | 0.1% | 4218.67 (4214.43 to 4219.96) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6249.5 (6243.0 to 6260.0) | 0.3% | 1600.18 (1597.44 to 1601.74) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 46.0 (45.7 to 47.3) | 3.5% | 2171.97 (2114.44 to 2188.76) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 191.6 (130.6 to 194.4) | 33.3% | 521.75 (514.27 to 765.70) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 779.2 (778.9 to 781.3) | 0.3% | 12832.51 (12799.81 to 12838.87) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1252.0 (1249.0 to 1261.0) | 1.0% | 7984.89 (7932.15 to 8009.05) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 77696.0 (77684.0 to 77820.0) | 0.2% | 12870.67 (12850.14 to 12872.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 116682.0 (116646.0 to 116798.0) | 0.1% | 8570.30 (8561.77 to 8572.92) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 45.9 (45.7 to 46.2) | 1.2% | 2180.50 (2162.86 to 2189.07) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 191.0 (130.1 to 192.8) | 32.8% | 523.46 (518.60 to 768.56) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 779.5 (779.1 to 782.1) | 0.4% | 12829.11 (12785.84 to 12834.98) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1250.5 (1247.0 to 1254.0) | 0.6% | 7995.50 (7975.49 to 8017.55) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 12389521.5 (12307960.0 to 12494939.0) | 1.5% | 49.36 (48.94 to 49.68) | 23543806 (23543798 to 23543828) | 12531 (12531 to 12531) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1249638.0 (1243999.0 to 1258850.0) | 1.2% | 489.32 (485.74 to 491.54) | 713150 (713149 to 779940) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 12852935.5 (12775584.0 to 13060212.0) | 2.2% | 47.46 (46.71 to 47.75) | 30349974 (30349968 to 30349993) | 10182 (10182 to 10182) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1128581.5 (1123702.0 to 1139987.0) | 1.4% | 540.50 (535.09 to 542.85) | 675918 (675916 to 675918) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 12047541.5 (12013155.0 to 12151655.0) | 1.1% | 50.76 (50.32 to 50.90) | 23543706 (23543700 to 23543721) | 12529 (12529 to 12529) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1209330.0 (1206468.0 to 1215028.0) | 0.7% | 505.63 (503.26 to 506.83) | 712821 (712819 to 712822) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 12450659.0 (12308099.0 to 12644016.0) | 2.7% | 49.00 (48.24 to 49.56) | 30349887 (30349878 to 30349897) | 10180 (10180 to 10180) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1079879.0 (1078298.0 to 1082035.0) | 0.3% | 564.88 (563.75 to 565.70) | 675590 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 639578.0 (638272.0 to 642003.0) | 0.6% | 956.07 (952.45 to 958.02) | 69578 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 471405.5 (470452.0 to 473644.0) | 0.7% | 1294.00 (1287.88 to 1296.62) | 69578 (69577 to 94193) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 72.8 (72.7 to 73.0) | 0.4% | 1374.29 (1370.67 to 1376.41) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 628.0 (623.1 to 631.2) | 1.3% | 159.25 (158.43 to 160.49) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5347.0 (5329.0 to 5378.0) | 0.9% | 1870.22 (1859.29 to 1876.61) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 24401.5 (24346.0 to 24450.0) | 0.4% | 409.81 (409.00 to 410.75) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 512915.5 (512185.0 to 517509.0) | 1.0% | 1949.64 (1932.33 to 1952.42) | 1007617 (1007616 to 1007617) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 832660.0 (825618.0 to 834914.0) | 1.1% | 1200.97 (1197.73 to 1211.21) | 2017184 (2017184 to 2017186) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 72.7 (72.4 to 73.3) | 1.3% | 1376.16 (1363.26 to 1381.84) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 653.8 (651.4 to 658.4) | 1.1% | 152.97 (151.88 to 153.52) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5326.5 (5320.0 to 5330.0) | 0.2% | 1877.48 (1876.17 to 1879.62) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 24410.0 (24323.0 to 24449.0) | 0.5% | 409.66 (409.01 to 411.14) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 233.6 (232.8 to 233.9) | 0.5% | 428.06 (427.62 to 429.58) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22196.0 (22193.0 to 22228.0) | 0.2% | 450.53 (449.89 to 450.59) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 777521.0 (767970.0 to 785913.0) | 2.3% | 1286.18 (1272.41 to 1302.13) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 236.7 (235.5 to 239.1) | 1.5% | 422.55 (418.18 to 424.71) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22262.0 (22170.0 to 22513.0) | 1.5% | 449.20 (444.20 to 451.06) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 449.1 (447.7 to 453.9) | 1.4% | 222.63 (220.33 to 223.36) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2931.0 (2918.0 to 2941.0) | 0.8% | 34.12 (34.00 to 34.27) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 32089.0 (31921.0 to 32268.0) | 1.1% | 311.63 (309.90 to 313.28) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 560337.5 (559750.0 to 561130.0) | 0.2% | 17.85 (17.82 to 17.87) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3122028.0 (3111199.0 to 3125629.0) | 0.5% | 320.30 (319.94 to 321.42) | 2015232 (2015232 to 2015233) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 55830965.5 (55787889.0 to 55926213.0) | 0.2% | 17.91 (17.88 to 17.93) | 2015712 (2015712 to 2015724) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1296.5 (1293.0 to 1299.0) | 0.5% | 77.14 (76.97 to 77.32) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 2912.0 (2898.0 to 2956.0) | 2.0% | 34.34 (33.83 to 34.51) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 304752.5 (304167.0 to 305803.0) | 0.5% | 32.81 (32.70 to 32.88) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 611925.5 (611167.0 to 612863.0) | 0.3% | 16.34 (16.32 to 16.36) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 749.8 (725.6 to 787.0) | 8.2% | 133.38 (127.06 to 137.82) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 357.9 (356.5 to 359.1) | 0.7% | 279.35 (278.46 to 280.51) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5293.5 (5192.0 to 5425.0) | 4.4% | 1889.42 (1843.48 to 1926.01) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 83428.0 (82375.0 to 87332.0) | 5.9% | 119.87 (114.51 to 121.40) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 454606.0 (452182.0 to 466997.0) | 3.3% | 2199.72 (2141.34 to 2211.50) | 335872 (335872 to 335872) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8525010.5 (8442433.0 to 8635101.0) | 2.3% | 117.30 (115.81 to 118.45) | 335952 (335952 to 335953) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 919.4 (897.2 to 947.7) | 5.5% | 108.77 (105.52 to 111.46) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 374.9 (374.2 to 380.6) | 1.7% | 266.70 (262.74 to 267.24) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 34583.0 (34312.0 to 35497.0) | 3.4% | 289.15 (281.71 to 291.44) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 95670.5 (94755.0 to 96361.0) | 1.7% | 104.53 (103.78 to 105.54) | 3536 (3536 to 3536) | 2 (2 to 2) |
