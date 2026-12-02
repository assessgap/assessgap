# 2025 holdout

Fixed population: 218492 appeals that rule25c supports with 3+ comps on 2026 records (68092 pro se, 150400 attorney). Bootstrap: 2000 replicates by neighborhood, the same draws for every method. Δ is against **shipped rule, 2025 records (honest baseline)**.

On 2025 records, 25 of them (0.01%) have no usable 2025 record and take a neutral score under every 2025-records method.

## AUC, pro se (n 68092)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.8188 | 0.8134 – 0.8243 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.8166 | 0.8110 – 0.8218 | -0.0023 | -0.0029 – -0.0016 |
| F1_first10_age0.25_miles2 | a | 0.8185 | 0.8130 – 0.8239 | -0.0003 | -0.0016 – +0.0010 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.8187 | 0.8132 – 0.8241 | -0.0001 | -0.0015 – +0.0012 |
| F3_logistic_rank_all_sales_district | measurement | 0.8322 | 0.8272 – 0.8372 | +0.0134 | +0.0115 – +0.0155 |

## AUC, attorney (n 150400)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.7800 | 0.7734 – 0.7864 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.7773 | 0.7708 – 0.7836 | -0.0027 | -0.0032 – -0.0021 |
| F1_first10_age0.25_miles2 | a | 0.7798 | 0.7729 – 0.7863 | -0.0001 | -0.0013 – +0.0012 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.7806 | 0.7739 – 0.7870 | +0.0006 | -0.0006 – +0.0018 |
| F3_logistic_rank_all_sales_district | measurement | 0.7963 | 0.7903 – 0.8020 | +0.0164 | +0.0140 – +0.0187 |

## AUC, all (n 218492)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.7904 | 0.7848 – 0.7957 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.7879 | 0.7824 – 0.7931 | -0.0025 | -0.0029 – -0.0021 |
| F1_first10_age0.25_miles2 | a | 0.7901 | 0.7843 – 0.7954 | -0.0002 | -0.0013 – +0.0008 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.7908 | 0.7850 – 0.7960 | +0.0004 | -0.0006 – +0.0014 |
| F3_logistic_rank_all_sales_district | measurement | 0.8051 | 0.8001 – 0.8097 | +0.0147 | +0.0127 – +0.0167 |

**Sanity check:** shipped rule, 2026 records (as in 2026-11-26), pro se AUC 0.8166 on 68092 appeals; the 2026-11-26 holdout reported 0.8166 on 68,092 for 2025.

## Township groups (pro se AUC Δ vs baseline; sorted township codes, round robin)

| method | group 1 | group 2 | group 3 | group 4 | group 5 | up |
|---|--:|--:|--:|--:|--:|--:|
| shipped rule, 2026 records (as in 2026-11-26) | -0.0027 | -0.0033 | -0.0014 | -0.0031 | -0.0011 | 0/5 |
| F1_first10_age0.25_miles2 | -0.0034 | +0.0017 | -0.0006 | -0.0018 | +0.0026 | 2/5 |
| F2_groups_landflag_first10_age0.5_miles2 | +0.0001 | +0.0001 | +0.0001 | -0.0020 | +0.0018 | 4/5 |
| F3_logistic_rank_all_sales_district | +0.0171 | +0.0083 | +0.0149 | +0.0147 | +0.0137 | 5/5 |

## Ship gate (plan.md)

| finalist | type | pro se Δ [95% CI] | ≥ +0.005, CI > 0 | 2023–24 gain | kept | ≥ half | attorney Δ, CI low | > −0.005 | groups up | ≥ 4/5 | passes |
|---|---|--:|:-:|--:|--:|:-:|--:|:-:|--:|:-:|:-:|
| F1_first10_age0.25_miles2 | a | -0.0003 [-0.0016, +0.0010] | no | +0.0034 | -9% | no | -0.0001, -0.0013 | yes | 2/5 | no | no |
| F2_groups_landflag_first10_age0.5_miles2 | b | -0.0001 [-0.0015, +0.0012] | no | +0.0065 | -2% | no | +0.0006, -0.0006 | yes | 4/5 | yes | no |
| F3_logistic_rank_all_sales_district | measurement | +0.0134 [+0.0115, +0.0155] | yes | +0.0103 | 130% | yes | +0.0164, +0.0140 | yes | 5/5 | yes | yes (measurement only) |

**Choice rule result: no eligible finalist passes. Nothing ships; the shipped rule stays.**

## Top 25% by score: reduction rate (share taken)

| method | pro se | attorney | Spearman, score vs % cut, pro se winners |
|---|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | 90.8% (25.0%) | 79.1% (25.0%) | 0.207 |
| shipped rule, 2026 records (as in 2026-11-26) | 90.7% (25.0%) | 79.0% (25.0%) | 0.204 |
| F1_first10_age0.25_miles2 | 90.7% (25.0%) | 79.1% (25.0%) | 0.206 |
| F2_groups_landflag_first10_age0.5_miles2 | 91.6% (25.0%) | 80.8% (25.0%) | 0.206 |
| F3_logistic_rank_all_sales_district | 92.7% (25.0%) | 82.2% (25.0%) | 0.121 |

## Sales coverage (the baseline's comps; sales dated in [Y−3-01-01, Y-01-01))

| filer | appeals | own usable sale | 3+ similar homes that sold | both |
|---|--:|--:|--:|--:|
| pro se | 68092 | 8.3% (5642) | 98.8% (67247) | 8.2% (5576) |
| attorney | 150400 | 9.1% (13670) | 98.2% (147622) | 8.9% (13425) |

## Group tables: share of appeals / reduction rate

The report's five groups: ≥+1% above the median and higher than ≥¾ of similar homes; ≥+1% and <¾; within ±1%; <−1% and higher than ≥¼; <−1% and <¼.

| method | appeals | group 1 | group 2 | group 3 | group 4 | group 5 |
|---|---|--:|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | 2023–24 pro se | 20.0% / 93.0% | 19.8% / 82.6% | 13.2% / 64.3% | 21.4% / 47.5% | 25.7% / 19.9% |
| shipped rule, 2025 records (honest baseline) | 2025 pro se | 19.7% / 92.3% | 19.1% / 84.2% | 13.2% / 67.2% | 20.8% / 51.9% | 27.3% / 24.2% |
| shipped rule, 2025 records (honest baseline) | 2025 attorney | 17.4% / 82.3% | 17.4% / 71.6% | 14.2% / 52.7% | 21.7% / 40.3% | 29.2% / 18.5% |
| shipped rule, 2026 records (as in 2026-11-26) | 2023–24 pro se | 20.0% / 93.0% | 19.8% / 82.5% | 13.1% / 64.2% | 21.4% / 47.4% | 25.8% / 20.4% |
| shipped rule, 2026 records (as in 2026-11-26) | 2025 pro se | 19.7% / 92.2% | 19.0% / 84.2% | 13.2% / 67.0% | 20.8% / 51.7% | 27.3% / 24.6% |
| shipped rule, 2026 records (as in 2026-11-26) | 2025 attorney | 17.4% / 82.1% | 17.5% / 71.5% | 14.1% / 52.8% | 21.7% / 40.1% | 29.3% / 18.9% |
| F1_first10_age0.25_miles2 | 2023–24 pro se | 17.4% / 93.6% | 20.1% / 85.1% | 13.3% / 66.5% | 22.6% / 49.2% | 26.5% / 20.0% |
| F1_first10_age0.25_miles2 | 2025 pro se | 16.6% / 92.7% | 19.2% / 86.1% | 13.2% / 69.4% | 22.5% / 54.8% | 28.4% / 24.7% |
| F1_first10_age0.25_miles2 | 2025 attorney | 14.5% / 82.5% | 17.6% / 75.0% | 14.2% / 54.6% | 23.4% / 42.1% | 30.3% / 18.9% |
| F2_groups_landflag_first10_age0.5_miles2 | 2023–24 pro se | 17.4% / 93.7% | 20.1% / 85.0% | 13.3% / 66.6% | 22.7% / 49.1% | 26.5% / 20.1% |
| F2_groups_landflag_first10_age0.5_miles2 | 2025 pro se | 16.6% / 92.8% | 19.3% / 86.1% | 13.1% / 68.9% | 22.6% / 55.0% | 28.4% / 24.8% |
| F2_groups_landflag_first10_age0.5_miles2 | 2025 attorney | 14.5% / 82.5% | 17.6% / 74.8% | 14.2% / 54.8% | 23.4% / 41.9% | 30.3% / 19.0% |

**F2_groups_landflag_first10_age0.5_miles2: the five groups, each split by whether the report flags the land assessment, ordered by rate** (group 0 is ranked last)

| appeals | group 0 | group 1 | group 2 | group 3 | group 4 | group 5 | group 6 | group 7 | group 8 | group 9 |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| 2023–24 pro se | 0.8% / 11.7% | 25.7% / 20.3% | 0.6% / 29.8% | 0.3% / 33.4% | 22.4% / 49.4% | 0.3% / 55.4% | 12.7% / 68.2% | 0.3% / 70.8% | 19.7% / 85.4% | 17.1% / 94.1% |
| 2025 pro se | 0.7% / 10.7% | 27.7% / 25.1% | 0.1% / 70.6% | 0.3% / 53.5% | 22.3% / 55.0% | 0.2% / 75.9% | 13.0% / 68.9% | 0.2% / 89.0% | 19.1% / 86.2% | 16.4% / 92.8% |
| 2025 attorney | 1.2% / 10.8% | 29.1% / 19.4% | 0.1% / 54.2% | 0.5% / 38.2% | 22.9% / 42.0% | 0.3% / 63.8% | 14.1% / 54.8% | 0.2% / 68.9% | 17.4% / 74.9% | 14.2% / 82.7% |

