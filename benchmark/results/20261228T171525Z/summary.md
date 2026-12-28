# Benchmark sample summary

Each cell shows the median, with the minimum and maximum in parentheses.
Spread is (maximum - minimum) / median for ns/op.

- `goos: darwin`
- `goarch: arm64`
- `pkg: github.com/dissipative/ribosome/benchmark`
- `cpu: Apple M1 Pro`

| Case | Samples | ns/op | Spread | MB/s | B/op | allocs/op |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 71.0 (70.3 to 73.4) | 4.4% | 1408.40 (1362.46 to 1422.26) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 444.0 (441.2 to 447.8) | 1.5% | 225.24 (223.29 to 226.64) | 672 (672 to 672) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 4824.5 (4773.0 to 4902.0) | 2.7% | 2072.84 (2039.89 to 2095.08) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 21996.0 (21949.0 to 22017.0) | 0.3% | 454.62 (454.19 to 455.60) | 10800 (10800 to 10800) | 10 (10 to 10) |
| `BenchmarkComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 435202.5 (434694.0 to 435550.0) | 0.2% | 2297.78 (2295.95 to 2300.47) | 1007618 (1007617 to 1007618) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 626412.0 (622555.0 to 627682.0) | 0.8% | 1596.39 (1593.16 to 1606.28) | 1009008 (1009008 to 1009078) | 28 (28 to 28) |
| `BenchmarkComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 69.8 (69.4 to 70.4) | 1.4% | 1431.92 (1421.17 to 1440.83) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 470.3 (467.0 to 472.8) | 1.2% | 212.65 (211.50 to 214.11) | 800 (800 to 800) | 11 (11 to 11) |
| `BenchmarkComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 4857.5 (4824.0 to 4918.0) | 1.9% | 2058.69 (2033.42 to 2072.99) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 22207.5 (22154.0 to 22222.0) | 0.3% | 450.30 (450.00 to 451.39) | 10928 (10928 to 10928) | 11 (11 to 11) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 215.7 (214.9 to 215.9) | 0.5% | 463.75 (463.09 to 465.41) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 20645.5 (20634.0 to 20667.0) | 0.2% | 484.38 (483.86 to 484.64) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 539014.0 (531764.0 to 544647.0) | 2.4% | 1855.24 (1836.05 to 1880.53) | 832 (832 to 839) | 18 (18 to 18) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 216.5 (215.4 to 217.2) | 0.8% | 461.94 (460.39 to 464.35) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 20650.5 (20413.0 to 20792.0) | 1.8% | 484.25 (480.96 to 489.87) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 26.2 (26.2 to 26.2) | 0.1% | 3813.30 (3809.07 to 3814.01) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 66.0 (65.4 to 66.5) | 1.6% | 1514.50 (1504.58 to 1528.34) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2372.0 (2370.0 to 2376.0) | 0.3% | 4216.12 (4208.32 to 4219.12) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4691.5 (4689.0 to 4696.0) | 0.1% | 2131.44 (2129.54 to 2132.82) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241312.5 (241040.0 to 241848.0) | 0.3% | 4144.02 (4134.83 to 4148.69) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240891.0 (240293.0 to 241103.0) | 0.3% | 4151.25 (4147.61 to 4161.58) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 26.2 (26.1 to 26.2) | 0.2% | 3822.61 (3815.78 to 3824.13) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 65.3 (65.1 to 65.6) | 0.8% | 1532.28 (1523.57 to 1536.36) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewDNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2371.0 (2369.0 to 2390.0) | 0.9% | 4216.99 (4183.88 to 4220.78) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewDNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4692.0 (4689.0 to 4701.0) | 0.3% | 2131.22 (2127.10 to 2132.55) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-small/mode=construct-8` | 6 | 25.9 (25.9 to 26.1) | 0.7% | 3853.57 (3831.37 to 3855.93) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-small/mode=construct-8` | 6 | 65.8 (65.5 to 66.0) | 0.8% | 1519.44 (1513.91 to 1525.90) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-medium/mode=construct-8` | 6 | 2370.5 (2370.0 to 2374.0) | 0.2% | 4218.16 (4212.67 to 4219.53) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-medium/mode=construct-8` | 6 | 4697.0 (4694.0 to 4705.0) | 0.2% | 2128.89 (2125.26 to 2130.60) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=unamb-large/mode=construct-8` | 6 | 241428.0 (241035.0 to 241516.0) | 0.2% | 4142.02 (4140.52 to 4148.77) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=unamb-large/mode=construct-8` | 6 | 240810.0 (240564.0 to 241222.0) | 0.3% | 4152.65 (4145.56 to 4156.91) | 872 (872 to 872) | 19 (19 to 19) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-small/mode=construct-8` | 6 | 25.9 (25.9 to 25.9) | 0.0% | 3859.32 (3858.26 to 3859.91) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-small/mode=construct-8` | 6 | 66.2 (65.4 to 66.8) | 2.1% | 1509.36 (1497.38 to 1529.37) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkNewRNA/impl=ribosome/input=amb-medium/mode=construct-8` | 6 | 2371.5 (2370.0 to 2373.0) | 0.1% | 4217.00 (4213.25 to 4218.93) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkNewRNA/impl=bio/input=amb-medium/mode=construct-8` | 6 | 4691.5 (4691.0 to 4694.0) | 0.1% | 2131.47 (2130.58 to 2131.87) | 80 (80 to 80) | 1 (1 to 1) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-small/mode=readonly-8` | 6 | 46.0 (45.7 to 46.3) | 1.3% | 2175.13 (2160.42 to 2188.84) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-small/mode=readonly-8` | 6 | 190.9 (190.2 to 191.3) | 0.6% | 523.96 (522.80 to 525.63) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-medium/mode=readonly-8` | 6 | 779.9 (779.0 to 780.6) | 0.2% | 12821.68 (12811.08 to 12837.19) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-medium/mode=readonly-8` | 6 | 1249.0 (1247.0 to 1252.0) | 0.4% | 8006.34 (7985.62 to 8019.37) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=unamb-large/mode=readonly-8` | 6 | 77688.5 (77641.0 to 77738.0) | 0.1% | 12871.90 (12863.65 to 12879.72) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=unamb-large/mode=readonly-8` | 6 | 116739.5 (116626.0 to 116909.0) | 0.2% | 8566.08 (8553.64 to 8574.40) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-small/mode=readonly-8` | 6 | 45.9 (45.5 to 46.3) | 1.7% | 2180.45 (2160.25 to 2196.56) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-small/mode=readonly-8` | 6 | 191.1 (190.2 to 191.6) | 0.7% | 523.13 (522.00 to 525.82) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkGCContent/impl=ribosome/input=amb-medium/mode=readonly-8` | 6 | 779.2 (778.7 to 780.1) | 0.2% | 12832.91 (12818.61 to 12841.10) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkGCContent/impl=bio/input=amb-medium/mode=readonly-8` | 6 | 1249.0 (1247.0 to 1250.0) | 0.2% | 8005.61 (7999.25 to 8017.65) | 48 (48 to 48) | 6 (6 to 6) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 446548.0 (445108.0 to 465592.0) | 4.6% | 1369.34 (1313.33 to 1373.78) | 970315 (970314 to 970315) | 125 (125 to 125) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1182238.5 (1168040.0 to 1349305.0) | 15.3% | 517.23 (453.18 to 523.51) | 713152 (713151 to 775567) | 128 (128 to 128) |
| `BenchmarkFASTAReadFile/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 838632.0 (835186.0 to 854538.0) | 2.3% | 727.37 (713.83 to 730.37) | 3252130 (3252125 to 3252132) | 24 (24 to 24) |
| `BenchmarkFASTAReadFile/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1125201.5 (1124160.0 to 1126790.0) | 0.2% | 542.12 (541.36 to 542.63) | 675918 (675918 to 675919) | 57 (57 to 57) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetA-small/mode=retain-8` | 6 | 405390.5 (402980.0 to 405821.0) | 0.7% | 1508.37 (1506.77 to 1517.39) | 970226 (970225 to 970228) | 123 (123 to 123) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetA-small/mode=retain-8` | 6 | 1135532.0 (1130112.0 to 1143610.0) | 1.2% | 538.50 (534.69 to 541.08) | 712822 (712822 to 712824) | 124 (124 to 124) |
| `BenchmarkFASTAParseBytes/impl=ribosome/input=datasetB-small/mode=retain-8` | 6 | 772516.0 (769547.0 to 781781.0) | 1.6% | 789.62 (780.27 to 792.67) | 3252035 (3252035 to 3252037) | 22 (22 to 22) |
| `BenchmarkFASTAParseBytes/impl=fastx/input=datasetB-small/mode=retain-8` | 6 | 1080221.5 (1078249.0 to 1081542.0) | 0.3% | 564.70 (564.01 to 565.73) | 675590 (675589 to 675590) | 53 (53 to 53) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetA-small/mode=discard-8` | 6 | 396810.5 (395164.0 to 397462.0) | 0.6% | 1540.99 (1538.46 to 1547.40) | 319592 (319592 to 319593) | 18 (18 to 18) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetA-small/mode=discard-8` | 6 | 563052.0 (562025.0 to 564556.0) | 0.4% | 1086.01 (1083.11 to 1087.99) | 69578 (69578 to 69578) | 54 (54 to 54) |
| `BenchmarkFASTADiscardOnly/impl=ribosome/input=datasetB-small/mode=discard-8` | 6 | 489278.0 (487875.0 to 504761.0) | 3.5% | 1246.74 (1208.49 to 1250.32) | 2039726 (2039724 to 2039726) | 20 (20 to 20) |
| `BenchmarkFASTADiscardOnly/impl=fastx/input=datasetB-small/mode=discard-8` | 6 | 470840.0 (469622.0 to 471374.0) | 0.4% | 1295.55 (1294.08 to 1298.91) | 69577 (69577 to 69578) | 54 (54 to 54) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 77.6 (77.4 to 77.9) | 0.6% | 1287.99 (1283.66 to 1291.72) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-small/mode=new-8` | 6 | 681.0 (678.6 to 685.0) | 0.9% | 146.86 (145.98 to 147.37) | 1344 (1344 to 1344) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5665.5 (5654.0 to 5675.0) | 0.4% | 1765.16 (1762.19 to 1768.59) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-medium/mode=new-8` | 6 | 25200.0 (25093.0 to 25285.0) | 0.8% | 396.82 (395.49 to 398.51) | 21600 (21600 to 21600) | 20 (20 to 20) |
| `BenchmarkReverseComplement/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 523960.5 (523524.0 to 524468.0) | 0.2% | 1908.54 (1906.70 to 1910.13) | 1007619 (1007618 to 1007620) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=unamb-large/mode=new-8` | 6 | 851575.0 (841194.0 to 870873.0) | 3.5% | 1174.30 (1148.27 to 1188.79) | 2017186 (2017184 to 2017189) | 38 (38 to 38) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-small/mode=new-8` | 6 | 75.8 (75.6 to 76.1) | 0.7% | 1319.64 (1314.54 to 1323.28) | 112 (112 to 112) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-small/mode=new-8` | 6 | 719.1 (715.1 to 722.0) | 1.0% | 139.05 (138.50 to 139.85) | 1600 (1600 to 1600) | 22 (22 to 22) |
| `BenchmarkReverseComplement/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 5681.5 (5671.0 to 5693.0) | 0.4% | 1760.11 (1756.59 to 1763.25) | 10240 (10240 to 10240) | 1 (1 to 1) |
| `BenchmarkReverseComplement/impl=bio/input=amb-medium/mode=new-8` | 6 | 25213.5 (25171.0 to 25325.0) | 0.6% | 396.62 (394.87 to 397.28) | 21856 (21856 to 21856) | 22 (22 to 22) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-small/mode=inplace-8` | 6 | 232.6 (232.2 to 233.7) | 0.6% | 429.90 (427.82 to 430.61) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-medium/mode=inplace-8` | 6 | 22128.0 (22091.0 to 22161.0) | 0.3% | 451.92 (451.23 to 452.67) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=unamb-large/mode=inplace-8` | 6 | 770201.5 (769007.0 to 774287.0) | 0.7% | 1298.37 (1291.51 to 1300.38) | 832 (832 to 832) | 18 (18 to 18) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-small/mode=inplace-8` | 6 | 235.7 (235.0 to 237.9) | 1.2% | 424.33 (420.26 to 425.59) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkReverseComplementInPlace/impl=bio/input=amb-medium/mode=inplace-8` | 6 | 22353.0 (22344.0 to 22376.0) | 0.1% | 447.37 (446.90 to 447.56) | 0 (0 to 0) | 0 (0 to 0) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 461.4 (459.1 to 465.5) | 1.4% | 216.76 (214.84 to 217.81) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-small/mode=new-8` | 6 | 2938.5 (2936.0 to 2962.0) | 0.9% | 34.03 (33.76 to 34.06) | 768 (768 to 768) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 32587.0 (32389.0 to 32724.0) | 1.0% | 306.87 (305.59 to 308.74) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-medium/mode=new-8` | 6 | 557997.5 (557656.0 to 558206.0) | 0.1% | 17.92 (17.91 to 17.93) | 21216 (21216 to 21216) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 3144492.5 (3139067.0 to 3148730.0) | 0.3% | 318.01 (317.59 to 318.57) | 2015234 (2015233 to 2015237) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=unamb-large/mode=new-8` | 6 | 55775123.5 (55661646.0 to 56304421.0) | 1.2% | 17.93 (17.76 to 17.97) | 2015712 (2015712 to 2015712) | 12 (12 to 12) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-small/mode=new-8` | 6 | 1299.5 (1296.0 to 1304.0) | 0.6% | 76.95 (76.71 to 77.16) | 256 (256 to 256) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-small/mode=new-8` | 6 | 3007.0 (2987.0 to 3021.0) | 1.1% | 33.26 (33.10 to 33.48) | 2368 (2368 to 2368) | 34 (34 to 34) |
| `BenchmarkTranslateSixFrames/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 302769.5 (300265.0 to 305995.0) | 1.9% | 33.03 (32.68 to 33.30) | 20736 (20736 to 20736) | 6 (6 to 6) |
| `BenchmarkTranslateSixFrames/impl=bio/input=amb-medium/mode=new-8` | 6 | 612658.0 (611570.0 to 613899.0) | 0.4% | 16.32 (16.29 to 16.35) | 43072 (43072 to 43072) | 34 (34 to 34) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-small/mode=new-8` | 6 | 751.0 (714.4 to 782.6) | 9.1% | 133.16 (127.78 to 139.97) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-small/mode=new-8` | 6 | 362.2 (360.3 to 363.7) | 0.9% | 276.05 (274.96 to 277.54) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-medium/mode=new-8` | 6 | 5362.0 (5323.0 to 5395.0) | 1.3% | 1864.97 (1853.48 to 1878.50) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-medium/mode=new-8` | 6 | 82621.5 (82168.0 to 83466.0) | 1.6% | 121.03 (119.81 to 121.70) | 3536 (3536 to 3536) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=unamb-large/mode=new-8` | 6 | 452456.0 (452057.0 to 452654.0) | 0.1% | 2210.16 (2209.19 to 2212.11) | 335873 (335872 to 335873) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=unamb-large/mode=new-8` | 6 | 8363725.5 (8358288.0 to 8371890.0) | 0.2% | 119.56 (119.45 to 119.64) | 335952 (335952 to 335955) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-small/mode=new-8` | 6 | 905.9 (885.1 to 927.5) | 4.7% | 110.39 (107.82 to 112.98) | 48 (48 to 48) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-small/mode=new-8` | 6 | 378.7 (377.0 to 382.0) | 1.3% | 264.09 (261.80 to 265.25) | 128 (128 to 128) | 2 (2 to 2) |
| `BenchmarkTranslate/impl=ribosome/input=amb-medium/mode=new-8` | 6 | 31681.5 (30425.0 to 32246.0) | 5.7% | 315.63 (310.12 to 328.68) | 3456 (3456 to 3456) | 1 (1 to 1) |
| `BenchmarkTranslate/impl=bio/input=amb-medium/mode=new-8` | 6 | 95238.0 (94223.0 to 96017.0) | 1.9% | 105.00 (104.15 to 106.13) | 3536 (3536 to 3536) | 2 (2 to 2) |
