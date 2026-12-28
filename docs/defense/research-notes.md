# Research notes for the defense: novelty, citation integrity, drafted text

*Researcher, 2026-11-28. Branch `refocus-causal`. Nothing in this file has been applied to the
report, paper or bib files. Every number in the drafted LaTeX is a `\D…` macro from
`latex-project-report/numbers.tex` (campaign `results/campaign-2026-11-28`). No number is retyped.*

**Scope of the search.** I used web search (standard and extended modes), Crossref, Semantic Scholar
and OpenAlex APIs, and I read the full text of the PDFs marked "full text" below. A search cannot show
that no such study exists. Each verdict says only what this search covered and found.

**Coordinator corrections applied.** Every experiment uses 3 replicas ("asym6" means slow-link
factor k = 6). No drafted sentence says the project extends Lima et al. to more replicas. Mahajan et
al. 2011 and Didona et al. 2018 were added to the search, with one drafted sentence each (§6.6).

---

## 1. Summary of findings

| Claim | Verdict | Nearest prior work |
|---|---|---|
| C1: measured triangle threshold for dependency waiting and causal anomalies, with an eventual control, in a KV store | **NEW as far as searched.** The condition itself is old (it is stated outright in 1994/95). | Adelstein & Singhal 1995 (condition, no store, no measurement); Schwarz & Mattern 1994 (condition); Saturn 2017 Fig. 6 (one link's delay swept 0–125 ms, but it measures how far a metadata tree's visibility exceeds optimal, not dependency waiting or anomalies); Lima et al. 2023 (2 replicas, real cloud, client-side reads, no sweep, no eventual/causal comparison) |
| C2: parameter-free replay of each run's history through the buffer rules, plus a closed-form ceiling | **PARTLY COVERED.** The replay's release rule is Saturn's *Definition 1 (optimal visibility time)*, applied recursively over the causal past. What is new as far as searched: evaluating that rule on each recorded run's history (with FIFO head-of-line added), checking it against the buffer's measured holds in every run, and the pair-counting ceiling. | Saturn 2017 Def. 1; Yen 2000 (analytical probability of causal-order violation from delay distributions); Guerreiro et al. 2020 (simulation with AWS latencies) |
| C3: cost of moving clients as a function of switching frequency, with ≈ C/(L0 + d̄/n) | **PARTLY COVERED.** Earlier work measures migration cost at one or a few shares of remote/migrating operations: Saturn (remote reads 0–40 %, throughput), Gesto (20 % migrations, migration-latency CDF, eventual baseline), TCCStore (0 % vs 25 % remote traffic). What is new as far as searched: a sweep of the switching interval over three orders of magnitude (n = 1…1024 and ∞), a closed-form model checked against it, and the eventual control's session violations counted. | Saturn 2017 §7.3.2 "Remote Reads"; Afonso et al. (Gesto) ICCCN 2020; Jiang et al. (TCCStore) ICPADS 2022; HAT 2013 (qualitative) |
| C4: every run's full history checked | Methodology. History checkers exist (Bouajjani 2017, Zennou 2022, Ouyang 2022, Elle 2020). None of the eventual/causal *performance* comparisons I read (Cure, DKVF, TCCStore, Saturn, Gesto, POCC) reports a history check. | — |

**Citation problems (details in §4):**
1. **mattern1995nonblocking / mattern95: content not verified.** The metadata is correct. I could not get the full text (Springer, closed). The abstract describes a *sender-buffering*, non-piggybacking causal-delivery protocol and does not mention the triangle inequality. **Schwarz & Mattern 1994** (*Distributed Computing* 7(3):149–174) does state the triangle-inequality view of causal delivery, explicitly (I quote it in §4). Recommendation: cite Schwarz & Mattern 1994 together with Adelstein & Singhal, and keep Mattern & Fünfrocken only after someone has read pp. 197–213.
2. **ferreira2025(benchmarking): content partly unverified.** The abstract covers strong vs weaker configurations of Cassandra, MongoDB and Redis. I could not confirm that *causal* reads are measured. The report's sentence "also report the relative cost of causal and weaker reads" should be softened (draft in §6.7).
3. **Saturn "measures the cost of migration"** (LitReview §Clients that Move, paper Related Work): Saturn measures throughput while the share of *remote reads* grows from 0 to 40 %. Each remote read requires an attach to the remote datacentre. That is a migration-cost sweep, and it weakens "they do not say how the cost scales with how often a client moves". The sentence must be rewritten (draft in §6.3).
4. **xu2026performant / geococo: exists, and the number is quoted correctly.** The wording "measured cloud latency data" is a little loose: the paper says "3 real-world WAN datasets", which are Alibaba Cloud inter-region metrics, AWS Network Manager inter-region metrics and WonderNetwork pings. paper/references.bib has `author = {Xu, D. and others}` and no pages; fill these in (§4).
5. Minor metadata items: TCCStore year differs between the two bibs (2023 vs 2022). `pocc` still has "TODO: verify exact title" (the title is verified). `gesto` has a placeholder title. `papadopoulos` lacks volume/pages. `gray94` has a TODO on pages (verified 243–252). Details in §4.
6. **Missing citations a reviewer will expect:** Lima et al. 2023; Gesto (Afonso et al. 2020), which measures migration latency with an eventual baseline; Saturn's Definition 1 next to the replay; Mahajan et al. 2011 for "strongest available model" (currently attributed to Lloyd et al., who cite Mahajan).

---

## 2. Search log (2026-11-28)

"FT" = full text read; "abs" = abstract or metadata only.

| # | Query / action | Source | Hits kept | Reason |
|---|---|---|---|---|
| 1 | Read Lima et al. PDF (local file) | local PDF, FT | Lima 2023 | Confirmed: 2 replicas (Ireland source, São Paulo replica), S3/DynamoDB/MongoDB, 200 repetitions (Jun–Nov 2020), five strategies, four Pareto optimal; §3.1 triangle remark; §4.7 human-paced interaction; §6 "more than a single pair of replicas" as future work |
| 2 | causal consistency triangle inequality network latency dependency wait geo-replicated key-value store (extended) | WebSearch | POCC, Okapi, Didona 2018, Eiger/COPS thesis, "Optimal Causal Access…" (RG) | None states a triangle-threshold measurement |
| 3 | causal consistency visibility latency topology "triangle inequality" Saturn | WebSearch | Saturn paper, Bravo thesis, Xiang & Vaidya 2018 | Saturn read in FT (row 7) |
| 4 | "Efficient Causal Access in Geo-Replicated Storage Systems" cited by | WebSearch + S2 API | 3 citing papers (2024–2026) | None is about causal waiting or topology (DR framework, green DCs, CRDT/IoT) |
| 5 | Semantic Scholar citations of Saturn (DOI 10.1145/3064176.3064210) | S2 API | 72 citing; kept Gesto, Engage, "Intrinsic cost of CC", Almeida 2026, Guerreiro 2020, K2, PaRiS, UniStore, Didona 2018 | Snowball |
| 6 | Semantic Scholar citations of POCC (10.1109/ICDCS.2017.192) | S2 API | ~35; kept Wren, PaRiS, TCCStore, Gesto, Orion, Guerreiro 2020, CC survey 2025 | Snowball; none sweeps the delay matrix |
| 7 | Saturn EuroSys 2017 PDF | webperso.info.ucl.ac.be, FT | Def. 1 (optimal visibility time); Fig. 6 (injected latency 0–125 ms on one link); §7.3.2 remote reads 0–40 %; GentleRain "furthest datacenter" | Bears on C1, C2, C3 |
| 8 | "The intrinsic cost of causal consistency" PaPoC 2020 | WebSearch, abs | van der Linde et al. 2020 | About metadata cost via ordered propagation; not waiting or topology |
| 9 | "Space-Optimal … Causal Delivery through Hybrid Buffering" | arXiv 2601.11487, FT (grep) | Almeida 2026 | Causal delivery buffering; describes Mattern & Fünfrocken as sender buffering; no triangle analysis |
| 10 | Gesto ("Combining High Throughput and Low Migration Latency…") | Crossref + MSc extended abstract, FT | Afonso, Bravo, Rodrigues ICCCN 2020 | Measures migration latency (W2: 20 % migrations) vs eventual, COPS, Occult, Saturn. Important for C3 |
| 11 | Crossref lookup of 12 key DOIs | api.crossref.org | all resolved | Metadata check (§4) |
| 12 | Crossref lookup of 25 further bib DOIs | api.crossref.org | all resolved | Metadata check (§4) |
| 13 | "Performant Synchronization in Geo-Distributed Databases" triangle inequality violation node pairs (extended) | WebSearch + arXiv 2511.22444 HTML, FT | GeoCoCo | Verified the "28 %–57 % of node pairs" quote and identified the datasets |
| 14 | Lumezanu … "Triangle inequality variations in the internet" IMC 2009 | WebSearch, abs | Lumezanu 2009 | TIVs in Internet latencies are real, not measurement error, and vary over time |
| 15 | Mattern Fünfrocken 1995 … triangle inequality (extended) | WebSearch | Springer listing, Almeida 2026, Cykas (Tong & Kuper) | Full text not accessible; abstract only |
| 16 | Adelstein Singhal … ICDCS 1995 triangle inequality (extended) | WebSearch + author's PDF, FT | Adelstein & Singhal 1995 | Verified: "If Z is greater than the sum of X and Y, then messages arrive at site C out of causal order" |
| 17 | Mattern … "triangle inequality" message delivery overtaking (extended) | WebSearch + holygrail.pdf, FT | Schwarz & Mattern 1994 | Verified explicit statement (quoted in §4) |
| 18 | S2 / OpenAlex abstract for 10.1007/3-540-60042-6_14 | APIs | — | Abstract elided by publisher; closed access |
| 19 | POCC dependencies already arrived / blocking | EPFL tech report, FT | POCC | Verified the "typically replicated after its dependencies" claim and the blocking probability |
| 20 | causal consistency client migration frequency cost measured (extended) | WebSearch | UniStore, CausalMesh (VLDB 2024 / arXiv 2508.15647) | Migration *protocols*; no switching-frequency sweep found |
| 21 | predicting causal consistency visibility latency from network delays analytical model trace replay (extended) | WebSearch | Okapi, GentleRain, Eunomia, Xiang & Vaidya | Visibility measured empirically; no history replay found |
| 22 | TCCStore 40 % latency 23 % throughput | arXiv 2211.03501, FT | TCCStore | Verified the numbers (Fig. 7, 25 % remote traffic, two Aliyun DCs) |
| 23 | "triangle inequality violation" replication consistency geo-distributed causal overtaking (extended) | WebSearch | GeoCoCo, Lima 2023 | Confirms that these two are the closest TIV + replication papers |
| 24 | "Streaming with causality: a practical approach" | WebSearch | — | Not locatable with confidence; not used |
| 25 | eventual consistency causal anomalies measured frequency (Existential Consistency) | WebSearch + Crossref | Lu et al. SOSP 2015 | Practical relevance: measured anomaly rates in Facebook TAO |
| 26 | SwiftCloud "Write Fast, Read in the Past" failover | WebSearch + Crossref | Zawirski et al. Middleware 2015 | Client failover between DCs; no switching-frequency sweep found in the snippets |
| 27 | "Engage: Session Guarantees for the Edge" ICCCN 2022 | WebSearch, abs | Engage | Edge session guarantees; evaluation not read |
| 28 | CausalMesh … client migration evaluation | WebSearch, abs | CausalMesh | Migration-safe causal cache; no frequency sweep reported in the abstract |
| 29 | probability of causal order violation analytical model message delays (extended) | WebSearch + Yen PDF, FT (abstract) | Yen RTCSA 2000; BCRB arXiv 2609.24018 | Analytical prediction of violation probability from delay distributions (related to C2) |
| 30 | causal consistency "remote update visibility" sweep injected latency topology (extended) | WebSearch | Gesto midterm, CC survey 2025 (ACM CSUR 57(9)) | Survey full text returned 403; not read |
| 31 | "Optimal Causal Access in Geo-Replicated Storage Systems" | WebSearch | — | Appears to be an alternative title of Lima 2023 on aggregators; no separate venue found |
| 32 | Orion PaPoC 2020; Causality Tracking Trade-offs NCA 2020 | WebSearch + Guerreiro PDF, FT (grep) | Guerreiro, Rodrigues, Preguiça 2020 | PeerSim simulation with AWS latencies; latency asymmetry raises the overhead of scalar/vector clocks; no triangle threshold |
| 33 | session guarantees cost switching replicas frequency load balancer (extended) | WebSearch | HAT, Terry 1994 | Qualitative only |
| 34 | eventual vs causal comparison emulated WAN netem delay matrix (extended) | WebSearch | Bolt-on (SIGMOD 2013) | Eventual baseline; no delay-matrix sweep found |
| 35 | DKVF COPS GentleRain CausalSpartan eventual | WebSearch, arXiv abs | DKVF | Verified the four protocols |
| 36 | Ferreira et al. 2025 YCSB consistency levels | OpenAlex abstract | Ferreira 2025 | Cassandra/MongoDB/Redis; causal not confirmed |
| 37 | Cure evaluation baselines | INRIA RR-8858, FT (grep) | Cure | Verified: EC, Eiger, GentleRain implemented in the same system; DCs 50 ms apart |
| 38 | HAT sticky availability | WebSearch | HAT | Verified: causal consistency is "sticky available" because RYW requires stickiness |
| 39 | Anna ICDE 2018 consistency levels | WebSearch | Anna | Causal lattice confirmed; the ICDE evaluation figure was not read (partial) |
| 40 | Azure Cosmos DB consistency levels | learn.microsoft.com, FT | Cosmos DB docs | Practical relevance (§5) |
| 41 | MongoDB causal consistency docs; Tyulenev SIGMOD 2019 | mongodb.com, FT; WebSearch | MongoDB docs, Tyulenev 2019 | Practical relevance |
| 42 | Redis Enterprise Active-Active causal consistency | redis.io, FT | Redis docs | Practical relevance; documented cost of causal (traffic × (N−2)) |
| 43 | Mahajan Alvisi Dahlin "Consistency, Availability, and Convergence" | WebSearch + UT TR PDF, FT (abstract) | UTCS TR-11-22 (2011) | Coordinator request; tight bound for RTC verified |
| 44 | Didona et al. "Causal Consistency and Latency Optimality: Friend or Foe?" | Crossref + arXiv abs | PVLDB 11(11):1618–1632 | Coordinator request; verified |

Papers named in the brief but not read in full this session: Okapi, Contrarian (in Didona 2018), Wren,
PaRiS, K2, Occult, CausalSpartan (evaluation), Eunomia, GentleRain, ChainReaction, SwiftCloud,
Bolt-on. My assessment of them comes from abstracts, search snippets and the descriptions in Saturn,
Cure and Guerreiro. None of those sources reports a delay-matrix sweep across the triangle threshold
or a switching-interval sweep. A reviewer could still find such an experiment inside one of these
evaluations. The safe formulation stays "our search found no study that …".

---

## 3. Novelty matrix

Legend: ✓ = done; (✓) = partly / a related variant; – = not done or not applicable; ? = not established
from the text I could read.

| Work | Causal guarantee | Triangle analysis | Measured waiting | Eventual control | Replay prediction w/o fitting | Switching-frequency cost | History checking |
|---|---|---|---|---|---|---|---|
| Schwarz & Mattern 1994 (Distrib. Comput.) | causal delivery (theory) | ✓ stated | – | – | – | – | – |
| Adelstein & Singhal 1995 (ICDCS) | Δ-causal delivery | ✓ stated, algorithm for length-2 chains | – | – | – | – | – |
| Mattern & Fünfrocken 1995 (LNCS 938) | causal delivery (sender buffering) | ? (not verified) | – | – | – | – | – |
| Yen 2000 (RTCSA) | causal message ordering | (✓) probabilistic delay models | – (analytical) | – | (✓) analytical probability from delay distributions | – | – |
| Saturn 2017 (EuroSys) | causal (metadata service) | (✓) implicit in Def. 1; one link's delay swept 0–125 ms (Fig. 6) | visibility latency | ✓ eventual baseline | (✓) Def. 1 = the release rule, used as a target, not run on histories | (✓) remote reads 0–40 % (throughput) | – |
| POCC 2017 (ICDCS / TR) | optimistic causal | – (states "dependencies typically arrive first") | ✓ blocking probability and time vs load | – (vs Cure*) | – | – | – |
| Cure 2016 (ICDCS) | TCC | – (uniform 50 ms) | visibility latency | ✓ | – | – | – |
| DKVF 2018 (ASE) | COPS, GentleRain, CausalSpartan | – | ? | ✓ | – | – | – |
| TCCStore 2022 (ICPADS) | tunable causal | – (2 DCs) | – | ✓ | – | (✓) 0 % vs 25 % remote traffic | – |
| Gesto 2020 (ICCCN)† | causal (edge) | – | ✓ migration latency CDF | ✓ | – | (✓) one migration share (20 %) | – |
| Guerreiro et al. 2020 (NCA) | causal (clock types) | (✓) latency asymmetry (simulated, AWS latencies) | visibility overhead (simulated) | – | – (simulation) | – | – |
| HAT 2013 (PVLDB) | analysis | – | – | – | – | (✓) stickiness, qualitative | – |
| Lima et al. 2023 (J Grid Comput.) | client-side causal reads | (✓) remark (§3.1), out-of-band path | ✓ retrieval time / requests, 2 replicas | – | – (fitted CDFs of arrival time) | – | – |
| GeoCoCo 2026 (PACMMOD) | geo-DB synchronization | ✓ TIV prevalence, exploited by routing | – | – | – | – | – |
| UniStore 2021 / CausalMesh 2024 | TCC / causal cache | – | – | – | – | (✓) migration protocol | – (CausalMesh: Dafny proof) |
| Bolt-on 2013 (SIGMOD) | causal shim | – | – | ✓ (Cassandra) | – | – | – |
| Existential Consistency 2015 (SOSP) | measures TAO (eventual) | – | – | n/a | – | – | ✓ (sampled trace checking) |
| Elle 2020 / Zennou 2022 / Ouyang 2022 | checkers | – | – | – | – | – | ✓ |
| **This project** | causal+ (dependency vectors) | ✓ measured, k = 1…6 | ✓ held share, visibility | ✓ | ✓ every run | ✓ n = 1…1024, ∞, closed form | ✓ every run, in full |

† From the MSc extended abstract of the same work (Afonso, IST). The ICCCN paper was not read.

---

## 4. Citation integrity

Metadata for every DOI below was checked against Crossref on 2026-11-28. "Content" means whether the
cited paper supports the sentence that cites it.

| Report key / paper key | Exists, metadata | Content supports the sentence? | Action |
|---|---|---|---|
| adelstein1995realtime / adelstein95 | ✓ ICDCS 1995, pp. 36–43, DOI 10.1109/ICDCS.1995.500000 | ✓ FT. p. 5: "The simplest form of a violation of causal ordering is due to the 'triangle inequality.' This occurs when a message that passes through a site takes less time to travel than one that is sent directly to the same destination. … If Z is greater than the sum of X and Y, then messages arrive at site C out of causal order." Their algorithm handles only length-two chains (they argue that suffices for multimedia). | None. (A journal version exists: Telecommunication Systems 7(1–3), 1997, pp. 59–74.) |
| mattern1995nonblocking / mattern95 | ✓ LNCS 938 (*Theory and Practice in Distributed Systems*, Birman, Mattern, Schiper eds.), pp. 197–213, DOI 10.1007/3-540-60042-6_14. The workshop was in 1994 and the volume appeared in 1995; S2 lists 1994. | **NOT VERIFIED.** Closed access. The abstract (via search snippets) says: "an algorithm to implement point-to-point causal order message delivery … which does not force the sender to wait and which does not piggyback control information". Almeida 2026 describes it as "a FIFO sender buffer … allowing a single unacked message in transit". I found no accessible text in which it states the triangle-inequality condition. | Add `schwarz1994holygrail` (below) as the explicit source. Keep M&F only after reading it. In the report, add `volume = {938}` and the editors. |
| *(new)* schwarz1994holygrail | ✓ *Distributed Computing* 7(3):149–174, 1994, DOI 10.1007/BF02277859 (Crossref) | ✓ FT, §6.1: "such a protocol ensures that the delivery of notification messages obeys the so-called triangle inequality [57], requiring that direct notification paths are always 'shorter' than indirect channels via some intermediate process, such that the direct messages arrive first". §7 (Fig. 20) gives the violation case: "a direct transmission from P1 to M takes longer than a transmission from P1 to M via P2, violating the triangle inequality". [57] is Pratt, LATIN'92. | Add (draft §7) |
| bravo2017saturn / saturn | ✓ EuroSys 2017, pp. 111–126, DOI 10.1145/3064176.3064210 | ✓ "implicit in Saturn's optimal visibility": Def. 1, vt = max(t_i + Δ(dc_o,dc_r), max over u_x ∈ H(u_i) of vt_x). ✓ RelatedTheory "GentleRain waits for the farthest replica": "in GentleRain, the lower-bound is determined by the latency to the furthest datacenter regardless of the originator of the update". **△ "measures the cost of migration":** what Saturn measures is "Remote Reads. We vary the percentage of remote reads from 0% up to 40%"; a client "first needs to attach to it"; "with 40% of remote reads, SATURN outperforms GentleRain by 15.7% and Cure by 60.5%". | Reword (draft §6.3); cite Def. 1 next to the replay (draft §6.4) |
| spirovska2017pocc / pocc | ✓ ICDCS 2017, pp. 2626–2629 (a 4-page short paper), DOI 10.1109/ICDCS.2017.192; title verified | ✓ (EPFL technical report version, FT): "a data item is typically replicated (and accessed) after its dependencies have already been propagated … Servers rarely incur such waiting overhead, because of the naturally consistent order of updates." The evaluation is on AWS (Oregon, Virginia, Ireland) and reports blocking probability "lower than 0.001" at moderate load. | Remove `note = {TODO: verify exact title}` in paper/references.bib |
| lumezanu2009triangle / lumezanu09 | ✓ IMC 2009, pp. 177–183, DOI 10.1145/1644893.1644914 | ✓ (abstract): TIVs in Internet latency matrices at several sizes and time granularities; shown not to be measurement error | None |
| xu2026performant / geococo | ✓ PACMMOD 4(1), 2026, pp. 1–28 (Article 63 per search snippet), DOI 10.1145/3786677; arXiv 2511.22444; 8 authors as in refe.bib | ✓ FT (arXiv HTML): "statistical data from 3 real-world WAN datasets indicate that 28 %-57 % of node pairs exhibit such violations". Datasets: [2] Alibaba Cloud inter-region latency metrics, [62] AWS Network Manager latency metrics, [76] WonderNetwork pings. | Optional precision edit: "in three wide-area latency datasets, two of them cloud inter-region measurements". paper/references.bib: replace `Xu, D. and others` with the 8 authors and add `pages = {1--28}` |
| bailis2013hat / hat | ✓ PVLDB 7(3):181–192, DOI 10.14778/2732232.2732237 | ✓ RYW requires stickiness, so causal consistency is "sticky available" | None |
| jiang2023tunable / tccstore | ✓ ICPADS 2022 (Xplore date Jan 2023), pp. 169–176, DOI 10.1109/ICPADS56603.2022.00030 | ✓ FT: "Causal consistency requires up to 40% higher latency and has up to 23% lower throughput than other session guarantees" (25 % remote traffic, client-thread sweep, two Aliyun DCs). △ The report says "than its tuned session guarantees"; the paper says "than other session guarantees". | Change "its tuned session guarantees" to "the individual session guarantees". Use one year in both bibs (2022 = conference year). Note for C3: TCCStore's 25 % remote traffic is itself a moving-client cost at one rate. |
| roohitavaf2018dkvf / dkvf | ✓ ASE 2018, pp. 912–915, DOI 10.1145/3238147.3240476 | ✓ (arXiv abstract): eventual, COPS, GentleRain, CausalSpartan implemented and compared | None |
| akkoorath2016cure / cure | ✓ ICDCS 2016, pp. 405–414, DOI 10.1109/ICDCS.2016.98 | ✓ FT (RR-8858): "We compare Cure to Eventual Consistency (EC) and an implementation of state-of-art causal consistency, i.e., Eiger and GentleRain … we have implemented eventual consistency, Eiger and GentleRain for comparison". DCs have a 50 ms delay between them (uniform, so the triangle holds). | None |
| ferreira2025benchmarking / ferreira2025 | ✓ IEEE Access 13:63428–63438, DOI 10.1109/ACCESS.2025.3558923 | △ The abstract covers "different data consistency configurations" of Cassandra, MongoDB, Redis, and degradation under *strong* configurations. **Causal reads not confirmed.** | Soften the report sentence (draft §6.7). The paper's "compare levels within one … engine" is fine. |
| roohitavaf2017causalspartan / causalspartan | ✓ SRDS 2017, pp. 184–193 | ✓ (uses HLC) | None |
| lloyd2011cops / cops | ✓ SOSP 2011, pp. 401–416, DOI 10.1145/2043556.2043593 | ✓ in substance, but the "strongest model available under partitions" result is Mahajan et al. 2011, which COPS cites | Add `mahajan2011cac` next to the claim (draft §6.6) |
| bolton | ✓ SIGMOD 2013, pp. 761–772 | ✓ (Cassandra as the eventual baseline) | None |
| anna | ✓ ICDE 2018, pp. 401–412 | (✓) The causal lattice is confirmed. The "compare eventual and causal on shared code" figure was not read. | Low risk; check the evaluation figure if time permits |
| pileus, quelea | ✓ (SOSP 2013 pp. 309–324; PLDI 2015 pp. 413–424) | Not re-read this session; consistent with their known evaluations | None |
| mongocausal (Tyulenev) | ✓ SIGMOD 2019, pp. 636–650, DOI 10.1145/3299869.3314049; first names: Misha, Andy, Asya, Randolph, Alyson, Jack | (✓) Per an author's blog, a read with afterClusterTime at a lagging secondary blocks until the secondary catches up | Expand initials if desired |
| gesto | ✓ DOI resolves to "Combining High Throughput and Low Migration Latency for Consistent Data Storage on the Edge", Nuno Afonso, Manuel Bravo, Luís Rodrigues, ICCCN 2020, pp. 1–11 | — (not cited in the text yet) | Replace the placeholder title (entry in §7). It should be **cited** for C3. |
| papadopoulos | ✓ IEEE TSE 47(8):1528–1543, 2021 | — | Fill the TODO |
| gray94 / gray1994quickly | ✓ pp. 243–252 | — | Remove the TODO |
| zennou | ✓ *Computing* 104(10):2181–2201 (online 2021, issue 2022) | — | None |
| little, hoefler, bouajjani, pbs, sessions, hlc, cap, linearizability, lamport, viotti, ouyang, elle, golab, indigo, chainreaction, paxi | ✓ metadata matches Crossref | not re-checked (background citations) | None |
| hu2025 | arXiv 2409.01576 exists (search hit) | not checked; the entry already flags "TODO: verify full author names" | Resolve before submission, or drop if uncited |

Side note: the refe.bib header says "Every entry is cited in the text", but `attiya1995sharing`,
`athalye2017porcupine` and `bravo2021unistore` are not cited by any report chapter (grep). That does
no harm, because BibTeX prints only cited entries, but the comment is inaccurate.

---

## 5. Practical relevance (verifiable sources)

| Source | What it says (quoted or close paraphrase) | Use in the defense |
|---|---|---|
| Microsoft, "Consistency level choices – Azure Cosmos DB", learn.microsoft.com/en-us/azure/cosmos-db/consistency-levels (page dated 2025-09-03, read 2026-11-28) | Five levels: strong, bounded staleness, session, consistent prefix, eventual. Session guarantees read-your-writes and write-follows-reads. "Session consistency is the most widely used consistency level for single-region and globally distributed applications." If a replica lacks the session token's data, "the client retries the read against extra available regions until data for the specified session token is retrieved." | A commercial geo-replicated store whose most-used level is a session guarantee. A moving client pays retries or waits, which is the cost E3 measures. |
| MongoDB Manual, "Read Isolation, Consistency, and Recency" and "Causal Consistency and Read and Write Concerns" (mongodb.com/docs, read 2026-11-28) | "MongoDB enables causal consistency through client sessions." The guarantees are read your writes, monotonic reads, monotonic writes and writes follow reads. "Clients require MongoDB drivers updated for MongoDB 3.6 or later." | Causal sessions in a widely deployed database |
| Tyulenev et al., SIGMOD 2019 (`mongocausal`, already in paper bib) | Cluster-wide hybrid logical clock; reads carry afterClusterTime and wait at lagging secondaries | The same HLC + wait mechanism that TriConsist measures |
| Redis, "Enable causal consistency" (Active-Active), redis.io/docs/latest/operate/rs/databases/active-active/causal-consistency/ (read 2026-11-28) | Optional causal consistency for Active-Active (geo-distributed) databases. "each instance maintains the order of operations it received from another instance and relays that information to all other N-2 instances … network traffic is increased by a factor of (N-2)." | A vendor that ships causal consistency as an opt-in with a documented cost. This is the practitioner's version of "when does causal cost anything". |
| Lu et al., "Existential Consistency: Measuring and Understanding Consistency at Facebook", SOSP 2015, pp. 295–310, DOI 10.1145/2815400.2815426 | Measured anomaly rates of eventually consistent TAO. The abstract reports 0.0004 % of reads to vertices would differ under linearizability; causal anomalies are bounded via the hierarchy rather than measured directly. | Anomalies under eventual consistency are rare but real at scale, which motivates the eventual-control anomaly counts |
| GeoCoCo (Xu et al. 2026) and Lumezanu 2009 | TIVs are common in WAN and cloud inter-region latency data | The condition C1 tests occurs in deployments |
| Microsoft, "Azure network round-trip latency statistics" (linked from the Cosmos DB page); AWS Network Manager latency metrics (GeoCoCo ref [62]) | Published inter-region latency matrices | An operator can check the triangle condition on a published matrix; this also supports the future-work item "real latency matrices" |

Not used, because not verified this session: Ajoux et al. HotOS 2015 ("Challenges to adopting stronger
consistency at scale"). It is relevant, but I did not confirm its metadata.

---

## 6. Drafted text (not applied)

### 6.1 BibTeX for Lima et al.

`latex-project-report/refe.bib` (full names, long venue):

```bibtex
@article{lima2023efficient,
  author  = {Stanley Lima and Filipe Araujo and Miguel de Oliveira Guerreiro and Jaime Correia and Andre Bento and Raul Barbosa},
  title   = {Efficient Causal Access in Geo-Replicated Storage Systems},
  journal = {Journal of Grid Computing},
  volume  = {21}, number = {1}, note = {Article~8}, year = {2023},
  doi     = {10.1007/s10723-022-09640-z}
}
```

`paper/references.bib` (short key, "Last, First"):

```bibtex
@article{lima23,
  author = {Lima, Stanley and Araujo, Filipe and de Oliveira Guerreiro, Miguel and Correia, Jaime and Bento, Andre and Barbosa, Raul},
  title = {Efficient Causal Access in Geo-Replicated Storage Systems},
  journal = {J. Grid Computing}, volume = {21}, number = {1}, note = {Art.~8},
  year = {2023}, doi = {10.1007/s10723-022-09640-z}}
```

(Crossref: volume 21, issue 1, published online 2023-01-28; the journal uses article number 8 with
20 pages.)

### 6.2 (a) LiteratureReview.tex, section "When Causal Updates Wait"

Insert after the Saturn sentence (before the POCC sentence):

```latex
Saturn's Definition~1 makes this precise: the optimal visibility time of an update at a data centre is
the later of its own arrival and the optimal visibility times of its causal predecessors there---a rule
that delays an update beyond its arrival only if some predecessor reaches that data centre later, along a
slower path. Lima et al.~\cite{lima2023efficient} meet the same condition from the client's side: with one
source and one replica (Ireland and S\~ao Paulo) of S3, DynamoDB and MongoDB, a client notified out of band by
a writer may not yet find the object at its nearby replica, because the triangle inequality need not hold for
message and replication delays; they propose client read strategies that trade latency against the number of
read requests, and note that human-paced interaction usually leaves time for replication to complete. Their
study does not compare causal with eventual replication, measure server-side buffering, or vary the delays.
```

In the first sentence of the section, replace
`Adelstein and Singhal~\cite{adelstein1995realtime}, … and Mattern and F\"unfrocken~\cite{mattern1995nonblocking}, studying causal \emph{message delivery},`
with the following (keep the M&F citation only after it has been read; see §4):

```latex
Adelstein and Singhal~\cite{adelstein1995realtime}, studying causal ordering for multimedia streams, and
Schwarz and Mattern~\cite{schwarz1994holygrail}, surveying causal \emph{message delivery},
```

### 6.3 LiteratureReview.tex, section "Clients that Move Between Replicas" (required, not optional)

The current second and third sentences overstate the gap. Replace them from
"Saturn~\cite{bravo2017saturn} supports clients…" to "…is a problem." with:

```latex
Several systems measure what moving costs. Saturn~\cite{bravo2017saturn} varies the share of remote reads,
each of which requires the client to attach to a remote data centre, from 0 to 40\% and reports that
throughput of GentleRain and Cure falls as the share grows; Gesto~\cite{afonso2020gesto} reports the
latency of client migrations, at one migration share, for eventual consistency, COPS, Occult, Saturn and
Gesto; and TCCStore~\cite{jiang2023tunable} compares causal and session guarantees with 0\% and 25\% remote
traffic. These measurements fix the share of moving operations, or vary it over a narrow range; they do not
relate the cost to how \emph{often} a client moves over a wide range, which decides whether, for example, a
load balancer that reassigns clients every few seconds is a problem.
```

### 6.4 RelatedTheory.tex, paragraph "Replay" (add one sentence)

After "…with the configured link delays predicts which deliveries wait.", add:

```latex
The release rule without the FIFO term is Saturn's definition of the optimal visibility time of an
update~\cite{bravo2017saturn}; what the replay adds is evaluating it, with per-origin FIFO order, on the
recorded history of each run and comparing it with the updates the buffer actually held.
```

### 6.5 (b) Introduction.tex, section "Gap Identification"

Replace the first two sentences ("The triangle-inequality condition itself is not new … known
qualitatively~\cite{bailis2013hat}.") with:

```latex
The triangle-inequality condition itself is not new: it was identified for causal \emph{message delivery}
in the 1990s~\cite{adelstein1995realtime,schwarz1994holygrail}, it underlies Saturn's definition of optimal
update visibility~\cite{bravo2017saturn}, and Lima et al.\ observe that it need not hold between two replicas
of a cloud store when clients notify each other out of band~\cite{lima2023efficient}. Systems that compare
eventual and causal consistency on one codebase~\cite{roohitavaf2018dkvf,akkoorath2016cure,jiang2023tunable}
vary load, locality and cluster size; the stickiness requirement for moving clients is known
qualitatively~\cite{bailis2013hat}, and the cost of moving has been measured at fixed or narrowly varied
shares of moving operations~\cite{bravo2017saturn,afonso2020gesto,jiang2023tunable}.
```

Then change item (c) of the following sentence to:

```latex
(c) measures how the cost of moving clients depends on how often they move, over three orders of magnitude of
the switching interval, against a closed-form model---
```

The last sentence stays: "…the contribution claimed is the measurement and the prediction, not the
discovery of the condition."

### 6.6 (c) paper/main.tex, Related Work, "Topology and client movement" (replacement paragraph)

```latex
\textbf{Topology and client movement.} The triangle condition is known for causal message
delivery~\cite{adelstein95,schwarz94} and underlies Saturn's optimal visibility time, the later of an update's
arrival and its predecessors' visibility~\cite{saturn}; our replay evaluates that rule, with FIFO order, on each
run's history. Lima et al.\ meet the condition between two cloud storage replicas when clients notify each other
out of band, and optimise client reads for it~\cite{lima23}. POCC observes that dependencies usually arrive
first and optimises for it~\cite{pocc}; our results say when that holds. HAT shows that causal consistency
needs sticky clients~\cite{hat}; Saturn (0--40\% remote reads)~\cite{saturn}, Gesto~\cite{gesto} and
TCCStore (25\% remote traffic)~\cite{tccstore} measure the cost of moving at fixed or narrowly varied shares.
We add the threshold measured with an eventual control, the per-run validated prediction, and the dependence
on the switching interval over three orders of magnitude.
```

(Adds `schwarz94`, `lima23` and `gesto`. It is a few lines longer; trim the POCC clause if page
space is tight.)

Requested by the coordinator, one sentence each for LiteratureReview.tex:

- Mahajan et al. 2011. Put it in §"Implementing Causal Consistency", after the COPS paragraph; the
  same citation can be added to Introduction l. 25–26 next to `lloyd2011cops`:

```latex
Mahajan et al.~\cite{mahajan2011cac} proved the bound behind this choice: in an always-available,
one-way convergent system no consistency stronger than real-time causal consistency can be provided, and
real-time causal consistency can be.
```

- Didona et al. 2018. Put it in §"Measuring the Cost of Causal Consistency", after the TCCStore sentence:

```latex
Didona et al.~\cite{didona2018causal} identify a further cost: read-only transactions that are latency-optimal
impose an overhead on writes that grows linearly with the number of clients, so their Contrarian protocol gives
up latency optimality to avoid it---a cost of transactional reads that our single-key store does not incur.
```

(The claim about "single-key" was checked: README.md and docs/DESIGN.md never mention transactions.)

### 6.7 Softened Ferreira sentence (LiteratureReview.tex, end of the first paragraph of "Measuring the Cost …")

Replace "…and benchmarks across database engines~\cite{ferreira2025benchmarking} also report the
relative cost of causal and weaker reads." with:

```latex
and benchmarks across database engines report the cost of their stronger consistency
configurations~\cite{ferreira2025benchmarking}.
```

(This keeps the Pileus/Quelea clause. It needs a small restructuring of the sentence.)

### 6.8 (d) The assumption "dependencies are created only through the store"

RelatedTheory.tex has no itemised assumption list. The assumptions are in a parenthesis at
l. 144–145. Replace that parenthesis:

```latex
Under the stated assumptions (sticky clients, FIFO links, every update sent directly from its origin, fixed
delays, and dependencies created only through the store),
```

and add this sentence right after the paragraph ends ("…Experiments~E1 and~E2 measure it in a key-value store."):

```latex
The last assumption excludes out-of-band communication: if a client learns of a write through a channel
outside the store---a message, a phone call, a shared screen---and then writes, the store sees no dependency
between the two writes and cannot enforce their order, and the relevant triangle runs through that channel
rather than through the replicas. Lima et al.~\cite{lima2023efficient} study exactly this case and handle it
on the client side.
```

paper/main.tex, §II "Condition", first sentence: replace
"with FIFO links and clients that stay on one replica." with:

```latex
with FIFO links and clients that stay on one replica and learn of others' writes only through the store (no
out-of-band communication, which would create dependencies the store cannot see~\cite{lima23}).
```

### 6.9 (e) Limitations line

Report, Conclusion.tex §Limitations, after "…behave differently.":

```latex
The condition and the replay assume that clients learn of each other's writes only through the store;
dependencies created out of band, as studied by Lima et al.~\cite{lima2023efficient}, are neither tracked by
the protocol nor covered by the condition.
```

Paper, §Threats to Validity, insert after "(global-stable-time protocols wait for the farthest replica regardless);":

```latex
dependencies only through the store (out-of-band ones~\cite{lima23} are not tracked);
```

### 6.10 Optional sentence citing results (macros only)

If the Lima paragraph needs a contrast with this project's results, use macros only. For example, in
LiteratureReview after the Lima sentence:

```latex
In our store, by contrast, updates written through the store waited only on triangle-violating delay
matrices: at most \DtriMaxBelow\% of updates were held with the slow link at most twice the others, and at
least \DtriMinAbove\% beyond, up to a ceiling of \DtriCeil\% (Chapter~\ref{ch:results}).
```

(The macros exist in numbers.tex. main.tex inputs `numbers` (l. 133) before LiteratureReview (l. 158).)

---

## 7. New/fixed bib entries (drafts)

refe.bib:

```bibtex
@article{schwarz1994holygrail,
  author  = {Reinhard Schwarz and Friedemann Mattern},
  title   = {Detecting Causal Relationships in Distributed Computations: In Search of the Holy Grail},
  journal = {Distributed Computing},
  volume  = {7}, number = {3}, pages = {149--174}, year = {1994},
  doi     = {10.1007/BF02277859}
}

@inproceedings{afonso2020gesto,
  author    = {Nuno Afonso and Manuel Bravo and Lu{\'\i}s Rodrigues},
  title     = {Combining High Throughput and Low Migration Latency for Consistent Data Storage on the Edge},
  booktitle = {Proceedings of the 29th International Conference on Computer Communications and Networks (ICCCN)},
  pages     = {1--11}, year = {2020},
  doi       = {10.1109/ICCCN49398.2020.9209720}
}

@techreport{mahajan2011cac,
  author      = {Prince Mahajan and Lorenzo Alvisi and Mike Dahlin},
  title       = {Consistency, Availability, and Convergence},
  institution = {Department of Computer Science, The University of Texas at Austin},
  number      = {UTCS TR-11-22}, year = {2011}
}

@article{didona2018causal,
  author  = {Diego Didona and Rachid Guerraoui and Jingjing Wang and Willy Zwaenepoel},
  title   = {Causal Consistency and Latency Optimality: Friend or Foe?},
  journal = {Proceedings of the VLDB Endowment},
  volume  = {11}, number = {11}, pages = {1618--1632}, year = {2018},
  doi     = {10.14778/3236187.3236210}
}
```

paper/references.bib: add `schwarz94` (as above, "Last, First" style) and `lima23` (§6.1). Replace the
placeholder `gesto` entry:

```bibtex
@inproceedings{gesto,
  author = {Afonso, Nuno and Bravo, Manuel and Rodrigues, Lu{\'\i}s},
  title = {Combining High Throughput and Low Migration Latency for Consistent Data Storage on the Edge},
  booktitle = {Proc. 29th International Conference on Computer Communications and Networks (ICCCN)},
  pages = {1--11}, year = {2020}, doi = {10.1109/ICCCN49398.2020.9209720}}
```

Gesto caveat: my description of its migration experiment (W2 = 70 % reads, 10 % updates, 20 %
migrations; migration-latency CDF vs eventual, COPS, Occult, Saturn) comes from the MSc extended
abstract by the first author (dpss.inesc-id.pt/~ler/reports/nunoafonsoea.pdf), not the ICCCN paper.
Check the ICCCN version before quoting any detail beyond "measures migration latency".

---

## 8. Verdict on the title and research question

The literature shows:
- the triangle condition dates from 1994/95, and its visibility rule is in Saturn;
- migration cost has been measured at fixed shares;
- Lima et al. already put "causal access" and "triangle inequality" in the geo-replicated cloud-storage
  setting.

What remains new as far as searched is the *measurement with an eventual control*, the *per-run
validated prediction*, the *switching-interval sweep with a closed form*, and *full history checking*.

The research question ("when does causal consistency cost anything?") fits that and can stay. The
paper title "When Is Causal Consistency Free?" is slightly at odds with the paper's own result: sticky
clients cost \DovhMin–\DovhMax % throughput, so causal consistency is never free in throughput, only
free of *waiting*. A reviewer can turn the title against the abstract. I recommend changing the title
to lead with measurement and prediction:

1. **"When Does Causal Consistency Cost Anything? Measuring and Predicting Dependency Waits and Client-Switching Costs in a Replicated Key-Value Store"**. This is closest to the current question and makes no claim to the condition.
2. **"Triangle Violations and Moving Clients: Measured and Predicted Costs of Causal Consistency"**. Shorter and suits a PaPoC submission.
3. **"Predicting When Causal Updates Wait: A Verified Measurement of Causal versus Eventual Replication"**. Puts C2 and C4 first, if the reviewer weighs the replay most.

None of the three implies that the project discovered the triangle condition, or that it extends
Lima et al. to more replicas.
