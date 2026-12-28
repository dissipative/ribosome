# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 71.1 (70.6 to 71.4) | 1.1% | 1406.74 (1399.90 to 1415.59) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 441.8 (440.2 to 443.3) | 0.7% | 226.34 (225.59 to 227.16) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 4824.0 (4809.0 to 4955.0) | 3.0% | 2072.95 (2018.08 to 2079.28) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 22015.0 (21937.0 to 22371.0) | 2.0% | 454.24 (447.01 to 455.85) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 435686.0 (434381.0 to 446530.0) | 2.8% | 2295.23 (2239.49 to 2302.13) | 1007617 (1007616 to 1007618) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 617760.0 (615766.0 to 621267.0) | 0.9% | 1618.75 (1609.61 to 1623.99) | 1009009 (1009008 to 1009067) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 73.6 (70.2 to 75.0) | 6.6% | 1358.80 (1333.59 to 1425.42) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 476.4 (470.1 to 478.7) | 1.8% | 209.91 (208.88 to 212.73) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 4918.0 (4876.0 to 4942.0) | 1.3% | 2033.53 (2023.37 to 2050.73) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22143.5 (22129.0 to 22223.0) | 0.4% | 451.60 (449.99 to 451.89) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 216.3 (215.6 to 220.9) | 2.5% | 462.37 (452.72 to 463.73) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20664.5 (20658.0 to 20672.0) | 0.1% | 483.91 (483.74 to 484.08) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 533459.5 (522878.0 to 543369.0) | 3.8% | 1874.55 (1840.37 to 1912.49) | 832 (832 to 839) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 213.0 (212.8 to 214.9) | 1.0% | 469.50 (465.31 to 469.89) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20439.5 (20427.0 to 20629.0) | 1.0% | 489.25 (484.76 to 489.56) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.0 (25.9 to 26.0) | 0.4% | 3849.36 (3841.70 to 3856.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 82.9 (82.5 to 85.7) | 3.9% | 1206.15 (1166.95 to 1212.67) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2374.0 (2369.0 to 2437.0) | 2.9% | 4212.49 (4103.26 to 4220.74) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6250.5 (6243.0 to 6290.0) | 0.8% | 1599.87 (1589.83 to 1601.92) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241589.5 (241160.0 to 243614.0) | 1.0% | 4139.25 (4104.86 to 4146.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 239910.5 (239723.0 to 240159.0) | 0.2% | 4168.23 (4163.90 to 4171.47) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.3 (26.3 to 26.3) | 0.2% | 3802.13 (3796.95 to 3804.07) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.8 (82.3 to 83.1) | 0.9% | 1208.38 (1203.44 to 1214.38) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2392.0 (2369.0 to 2465.0) | 4.0% | 4180.82 (4056.87 to 4220.62) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6247.0 (6246.0 to 6253.0) | 0.1% | 1600.76 (1599.25 to 1601.09) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.0 (26.0 to 26.0) | 0.2% | 3849.77 (3844.28 to 3851.06) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 82.9 (82.8 to 83.0) | 0.3% | 1206.51 (1204.76 to 1208.40) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2455.0 (2438.0 to 2463.0) | 1.0% | 4073.24 (4059.78 to 4102.19) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 6264.5 (6245.0 to 6604.0) | 5.7% | 1596.31 (1514.28 to 1601.37) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241185.0 (241019.0 to 241886.0) | 0.4% | 4146.19 (4134.18 to 4149.06) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240217.0 (239443.0 to 240364.0) | 0.4% | 4162.91 (4160.35 to 4176.37) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.1 (25.9 to 27.0) | 4.0% | 3836.93 (3709.02 to 3860.11) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 82.8 (82.5 to 83.2) | 0.8% | 1207.09 (1202.14 to 1211.45) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2406.5 (2389.0 to 2416.0) | 1.1% | 4155.27 (4138.33 to 4185.72) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 6407.5 (6267.0 to 6485.0) | 3.4% | 1560.66 (1542.07 to 1595.54) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 45.6 (45.4 to 46.1) | 1.7% | 2193.88 (2167.34 to 2205.28) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 191.3 (190.5 to 194.5) | 2.1% | 522.73 (514.24 to 525.07) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 779.2 (778.5 to 781.0) | 0.3% | 12833.17 (12803.99 to 12845.16) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1250.0 (1248.0 to 1251.0) | 0.2% | 8001.32 (7992.77 to 8013.55) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 78000.0 (77693.0 to 80824.0) | 4.0% | 12820.56 (12372.49 to 12871.25) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 118185.0 (117266.0 to 120070.0) | 2.4% | 8461.29 (8328.49 to 8527.61) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 45.6 (45.5 to 45.9) | 1.0% | 2190.76 (2179.15 to 2200.06) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 191.9 (131.0 to 194.0) | 32.8% | 521.05 (515.54 to 763.28) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 778.9 (778.7 to 779.7) | 0.1% | 12838.69 (12825.97 to 12841.52) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1250.0 (1249.0 to 1251.0) | 0.2% | 7999.99 (7991.10 to 8007.10) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 427742.5 (425624.0 to 428096.0) | 0.6% | 1429.55 (1428.37 to 1436.66) | 985371 (985370 to 985372) | 126 (126 to 126) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1277763.0 (1247527.0 to 1326616.0) | 6.2% | 478.61 (460.93 to 490.15) | 781350 (713150 to 845328) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 851345.5 (825579.0 to 879088.0) | 6.3% | 716.66 (693.90 to 738.87) | 3252168 (3252165 to 3252169) | 24 (24 to 24) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1137652.5 (1136662.0 to 1139408.0) | 0.2% | 536.19 (535.36 to 536.66) | 675918 (675918 to 675919) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 376573.5 (374373.0 to 377951.0) | 1.0% | 1623.80 (1617.88 to 1633.34) | 985282 (985281 to 985283) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1221408.5 (1214077.0 to 1248777.0) | 2.8% | 500.63 (489.66 to 503.66) | 712824 (712822 to 779617) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 764246.5 (755048.0 to 765349.0) | 1.3% | 798.17 (797.02 to 807.89) | 3252078 (3252076 to 3252082) | 22 (22 to 22) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1084176.5 (1082795.0 to 1088984.0) | 0.6% | 562.63 (560.15 to 563.36) | 675589 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetA-small/mode=discard-8` | 6 | 389079.5 (386154.0 to 403763.0) | 4.5% | 1571.63 (1514.45 to 1583.51) | 319593 (319592 to 319593) | 18 (18 to 18) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 638646.0 (636919.0 to 655494.0) | 2.9% | 957.46 (932.85 to 960.06) | 69577 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetB-small/mode=discard-8` | 6 | 474496.0 (473229.0 to 474819.0) | 0.3% | 1285.57 (1284.70 to 1289.01) | 2039725 (2039724 to 2039727) | 20 (20 to 20) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 471342.5 (470694.0 to 471906.0) | 0.3% | 1294.17 (1292.63 to 1295.96) | 69577 (69577 to 69577) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 76.9 (76.8 to 77.3) | 0.6% | 1299.57 (1293.96 to 1301.26) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 672.2 (669.3 to 674.7) | 0.8% | 148.77 (148.22 to 149.41) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5601.0 (5592.0 to 5617.0) | 0.4% | 1785.38 (1780.43 to 1788.35) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25146.5 (25121.0 to 25184.0) | 0.3% | 397.67 (397.08 to 398.08) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 522677.5 (520579.0 to 524371.0) | 0.7% | 1913.23 (1907.05 to 1920.94) | 1007619 (1007618 to 1007619) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 862146.0 (843358.0 to 867179.0) | 2.8% | 1159.89 (1153.17 to 1185.74) | 2017188 (2017185 to 2017197) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 75.4 (75.1 to 75.5) | 0.6% | 1326.25 (1324.36 to 1331.86) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 710.1 (708.7 to 712.4) | 0.5% | 140.82 (140.37 to 141.11) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5612.5 (5601.0 to 5649.0) | 0.9% | 1781.74 (1770.26 to 1785.32) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25241.0 (25210.0 to 25297.0) | 0.3% | 396.19 (395.30 to 396.67) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 233.7 (232.5 to 234.4) | 0.8% | 427.92 (426.68 to 430.15) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22252.5 (22239.0 to 22355.0) | 0.5% | 449.38 (447.33 to 449.66) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 762773.5 (758591.0 to 770305.0) | 1.5% | 1311.01 (1298.19 to 1318.23) | 832 (832 to 835) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 234.8 (234.0 to 236.3) | 1.0% | 425.98 (423.22 to 427.35) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22229.5 (22207.0 to 22341.0) | 0.6% | 449.86 (447.60 to 450.31) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 467.4 (467.0 to 469.4) | 0.5% | 213.95 (213.02 to 214.12) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2948.0 (2938.0 to 2969.0) | 1.1% | 33.92 (33.68 to 34.03) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 33484.5 (33290.0 to 33867.0) | 1.7% | 298.64 (295.27 to 300.39) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 557182.5 (556680.0 to 558832.0) | 0.4% | 17.95 (17.89 to 17.96) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3214286.5 (3212257.0 to 3216163.0) | 0.1% | 311.11 (310.93 to 311.31) | 2015234 (2015232 to 2015236) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 55758055.5 (55715394.0 to 55786463.0) | 0.1% | 17.93 (17.93 to 17.95) | 2015712 (2015712 to 2015724) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1301.0 (1298.0 to 1302.0) | 0.3% | 76.85 (76.83 to 77.04) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 3000.5 (2978.0 to 3018.0) | 1.3% | 33.33 (33.14 to 33.58) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 306132.0 (305882.0 to 307472.0) | 0.5% | 32.66 (32.52 to 32.69) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 612362.5 (611904.0 to 613688.0) | 0.3% | 16.33 (16.29 to 16.34) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 747.2 (709.7 to 763.5) | 7.2% | 133.85 (130.98 to 140.91) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 360.9 (358.6 to 362.5) | 1.1% | 277.12 (275.90 to 278.89) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5324.0 (5308.0 to 5371.0) | 1.2% | 1878.31 (1861.86 to 1883.78) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 83395.0 (83192.0 to 83963.0) | 0.9% | 119.91 (119.10 to 120.20) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 449135.0 (448341.0 to 449742.0) | 0.3% | 2226.50 (2223.50 to 2230.44) | 335872 (335872 to 335873) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8368525.5 (8360522.0 to 8369874.0) | 0.1% | 119.50 (119.48 to 119.61) | 335952 (335952 to 335952) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 917.0 (895.4 to 935.6) | 4.4% | 109.06 (106.88 to 111.68) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 379.6 (376.6 to 380.7) | 1.1% | 263.44 (262.69 to 265.55) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 33630.5 (32860.0 to 34786.0) | 5.7% | 297.35 (287.48 to 304.32) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 95503.5 (95139.0 to 95969.0) | 0.9% | 104.71 (104.20 to 105.11) | 3536 (3536 to 3536) | 2 (2 to 2) |
