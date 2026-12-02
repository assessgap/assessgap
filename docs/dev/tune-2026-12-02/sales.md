Output of `tune sales -cache data/tune2` (2023–2024, blinded database).

Sales signals, 2023–2024, fixed population 366126 appeals; shipped rule on 2025 records. Sales window: [Y-3-01-01, Y-01-01).

| signal | filer | coverage | AUC, covered | shipped rank AUC, covered | AUC, everyone | 2023 / 2024 coverage |
|---|---|--:|--:|--:|--:|--:|
| own level, time-adjusted | pro se | 10.5% (11724) | 0.5221 | 0.8223 | 0.5032 | 11.0% / 10.0% |
| own level, time-adjusted | attorney | 10.4% (26545) | 0.5224 | 0.7580 | 0.5038 | 10.4% / 10.5% |
| own level, price as sold | pro se | 10.5% (11724) | 0.5160 | 0.8223 | 0.5010 | 11.0% / 10.0% |
| own level, price as sold | attorney | 10.4% (26545) | 0.5149 | 0.7580 | 0.5007 | 10.4% / 10.5% |
| own level ÷ median level of similar homes that sold (3+) | pro se | 10.4% (11601) | 0.5185 | 0.8231 | 0.5035 | 10.8% / 9.9% |
| own level ÷ median level of similar homes that sold (3+) | attorney | 10.3% (26165) | 0.5070 | 0.7592 | 0.5021 | 10.2% / 10.4% |
| median level of similar homes that sold (3+), no own sale needed | pro se | 99.0% (110900) | 0.5367 | 0.8338 | 0.5365 | 99.1% / 98.9% |
| median level of similar homes that sold (3+), no own sale needed | attorney | 98.4% (250118) | 0.5593 | 0.7851 | 0.5588 | 98.5% / 98.4% |
