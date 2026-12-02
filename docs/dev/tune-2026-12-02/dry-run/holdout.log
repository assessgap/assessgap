# DRY RUN on 2024 (a tuning year standing in for 2025; these numbers mean nothing for the gate)

Fixed population: 185674 appeals that rule25c supports with 3+ comps on 2026 records (57684 pro se, 127990 attorney). Bootstrap: 2000 replicates by neighborhood, the same draws for every method. Δ is against **shipped rule, 2025 records (honest baseline)**.

On 2025 records, 47 of them (0.03%) have no usable 2025 record and take a neutral score under every 2025-records method.

## AUC, pro se (n 57684)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.8311 | 0.8257 – 0.8365 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.8287 | 0.8233 – 0.8340 | -0.0024 | -0.0030 – -0.0017 |
| F1_first10_age0.25_miles2 | a | 0.8334 | 0.8277 – 0.8388 | +0.0023 | +0.0006 – +0.0039 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.8360 | 0.8304 – 0.8412 | +0.0049 | +0.0029 – +0.0067 |
| F3_logistic_rank_all_sales_district | measurement | 0.8427 | 0.8378 – 0.8477 | +0.0116 | +0.0098 – +0.0136 |

## AUC, attorney (n 127990)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.7760 | 0.7690 – 0.7825 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.7729 | 0.7659 – 0.7794 | -0.0031 | -0.0037 – -0.0026 |
| F1_first10_age0.25_miles2 | a | 0.7775 | 0.7710 – 0.7837 | +0.0015 | +0.0000 – +0.0029 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.7792 | 0.7727 – 0.7853 | +0.0032 | +0.0010 – +0.0053 |
| F3_logistic_rank_all_sales_district | measurement | 0.7865 | 0.7796 – 0.7929 | +0.0105 | +0.0082 – +0.0126 |

## AUC, all (n 185674)

| method | type | AUC | 95% CI | Δ vs baseline | 95% CI of Δ |
|---|---|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | baseline | 0.7931 | 0.7870 – 0.7988 | | |
| shipped rule, 2026 records (as in 2026-11-26) | baseline | 0.7903 | 0.7842 – 0.7960 | -0.0028 | -0.0033 – -0.0024 |
| F1_first10_age0.25_miles2 | a | 0.7950 | 0.7890 – 0.8004 | +0.0018 | +0.0006 – +0.0031 |
| F2_groups_landflag_first10_age0.5_miles2 | b | 0.7972 | 0.7912 – 0.8027 | +0.0041 | +0.0023 – +0.0058 |
| F3_logistic_rank_all_sales_district | measurement | 0.8044 | 0.7983 – 0.8098 | +0.0112 | +0.0093 – +0.0130 |

**Sanity check:** shipped rule, 2026 records (as in 2026-11-26), pro se AUC 0.8287 on 57684 appeals; the 2026-11-26 holdout reported 0.8166 on 68,092 for 2025.

## Township groups (pro se AUC Δ vs baseline; sorted township codes, round robin)

| method | group 1 | group 2 | group 3 | group 4 | group 5 | up |
|---|--:|--:|--:|--:|--:|--:|
| shipped rule, 2026 records (as in 2026-11-26) | -0.0018 | -0.0035 | -0.0018 | -0.0023 | -0.0019 | 0/5 |
| F1_first10_age0.25_miles2 | +0.0015 | +0.0028 | +0.0032 | -0.0011 | +0.0037 | 4/5 |
| F2_groups_landflag_first10_age0.5_miles2 | +0.0077 | +0.0008 | +0.0044 | +0.0040 | +0.0121 | 5/5 |
| F3_logistic_rank_all_sales_district | +0.0155 | +0.0059 | +0.0130 | +0.0092 | +0.0194 | 5/5 |

## Ship gate (plan.md)

| finalist | type | pro se Δ [95% CI] | ≥ +0.005, CI > 0 | 2023–24 gain | kept | ≥ half | attorney Δ, CI low | > −0.005 | groups up | ≥ 4/5 | passes |
|---|---|--:|:-:|--:|--:|:-:|--:|:-:|--:|:-:|:-:|
| F1_first10_age0.25_miles2 | a | +0.0023 [+0.0006, +0.0039] | no | +0.0034 | 68% | yes | +0.0015, +0.0000 | yes | 4/5 | yes | no |
| F2_groups_landflag_first10_age0.5_miles2 | b | +0.0049 [+0.0029, +0.0067] | no | +0.0065 | 75% | yes | +0.0032, +0.0010 | yes | 5/5 | yes | no |
| F3_logistic_rank_all_sales_district | measurement | +0.0116 [+0.0098, +0.0136] | yes | +0.0103 | 113% | yes | +0.0105, +0.0082 | yes | 5/5 | yes | yes (measurement only) |

**Choice rule result: no eligible finalist passes. Nothing ships; the shipped rule stays.**

## Top 25% by score: reduction rate (share taken)

| method | pro se | attorney | Spearman, score vs % cut, pro se winners |
|---|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | 90.6% (25.0%) | 74.2% (25.0%) | 0.258 |
| shipped rule, 2026 records (as in 2026-11-26) | 90.5% (25.0%) | 73.9% (25.0%) | 0.256 |
| F1_first10_age0.25_miles2 | 90.4% (25.0%) | 74.5% (25.0%) | 0.249 |
| F2_groups_landflag_first10_age0.5_miles2 | 91.5% (25.0%) | 75.6% (25.0%) | 0.251 |
| F3_logistic_rank_all_sales_district | 92.7% (25.0%) | 76.7% (25.0%) | 0.189 |

## Sales coverage (the baseline's comps; sales dated in [Y−3-01-01, Y-01-01))

| filer | appeals | own usable sale | 3+ similar homes that sold | both |
|---|--:|--:|--:|--:|
| pro se | 57684 | 10.0% (5771) | 98.9% (57064) | 9.9% (5710) |
| attorney | 127990 | 10.5% (13489) | 98.4% (125901) | 10.4% (13290) |

## Group tables: share of appeals / reduction rate

The report's five groups: ≥+1% above the median and higher than ≥¾ of similar homes; ≥+1% and <¾; within ±1%; <−1% and higher than ≥¼; <−1% and <¼.

| method | appeals | group 1 | group 2 | group 3 | group 4 | group 5 |
|---|---|--:|--:|--:|--:|--:|
| shipped rule, 2025 records (honest baseline) | 2023–24 pro se | 20.0% / 93.0% | 19.8% / 82.6% | 13.2% / 64.3% | 21.4% / 47.5% | 25.7% / 19.9% |
| shipped rule, 2025 records (honest baseline) | 2024 pro se | 19.6% / 92.4% | 19.2% / 81.3% | 12.9% / 61.5% | 21.5% / 45.0% | 26.9% / 18.9% |
| shipped rule, 2025 records (honest baseline) | 2024 attorney | 15.1% / 78.4% | 17.9% / 66.4% | 13.2% / 48.6% | 23.4% / 34.9% | 30.4% / 15.4% |
| shipped rule, 2026 records (as in 2026-11-26) | 2023–24 pro se | 20.0% / 93.0% | 19.8% / 82.5% | 13.1% / 64.2% | 21.4% / 47.4% | 25.8% / 20.4% |
| shipped rule, 2026 records (as in 2026-11-26) | 2024 pro se | 19.7% / 92.2% | 19.2% / 81.2% | 12.8% / 61.4% | 21.4% / 44.9% | 27.0% / 19.3% |
| shipped rule, 2026 records (as in 2026-11-26) | 2024 attorney | 15.1% / 78.1% | 17.9% / 66.2% | 13.1% / 48.5% | 23.4% / 34.9% | 30.5% / 15.8% |
| F1_first10_age0.25_miles2 | 2023–24 pro se | 17.4% / 93.6% | 20.1% / 85.1% | 13.3% / 66.5% | 22.6% / 49.2% | 26.5% / 20.0% |
| F1_first10_age0.25_miles2 | 2024 pro se | 16.8% / 92.9% | 19.4% / 84.0% | 13.0% / 64.2% | 22.9% / 47.1% | 27.9% / 19.1% |
| F1_first10_age0.25_miles2 | 2024 attorney | 12.6% / 78.9% | 17.7% / 69.5% | 13.1% / 50.4% | 25.0% / 37.0% | 31.6% / 15.5% |
| F2_groups_landflag_first10_age0.5_miles2 | 2023–24 pro se | 17.4% / 93.7% | 20.1% / 85.0% | 13.3% / 66.6% | 22.7% / 49.1% | 26.5% / 20.1% |
| F2_groups_landflag_first10_age0.5_miles2 | 2024 pro se | 16.8% / 92.9% | 19.4% / 83.8% | 13.0% / 64.1% | 22.9% / 47.2% | 27.8% / 19.1% |
| F2_groups_landflag_first10_age0.5_miles2 | 2024 attorney | 12.5% / 79.0% | 17.7% / 69.5% | 13.1% / 50.2% | 25.0% / 37.1% | 31.7% / 15.6% |

**F2_groups_landflag_first10_age0.5_miles2: the five groups, each split by whether the report flags the land assessment, ordered by rate** (group 0 is ranked last)

| appeals | group 0 | group 1 | group 2 | group 3 | group 4 | group 5 | group 6 | group 7 | group 8 | group 9 |
|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|--:|
| 2023–24 pro se | 0.8% / 11.7% | 25.7% / 20.3% | 0.6% / 29.8% | 0.3% / 33.4% | 22.4% / 49.4% | 0.3% / 55.4% | 12.7% / 68.2% | 0.3% / 70.8% | 19.7% / 85.4% | 17.1% / 94.1% |
| 2024 pro se | 1.0% / 10.4% | 26.8% / 19.5% | 0.6% / 27.2% | 0.4% / 36.3% | 22.6% / 47.3% | 0.4% / 60.3% | 12.4% / 65.8% | 0.3% / 75.8% | 19.0% / 84.3% | 16.5% / 93.2% |
| 2024 attorney | 1.8% / 11.4% | 29.9% / 15.8% | 0.7% / 25.3% | 0.8% / 35.3% | 24.2% / 37.2% | 0.6% / 63.2% | 12.4% / 51.6% | 0.5% / 68.1% | 17.1% / 69.7% | 12.0% / 79.4% |

