# Portuguese edition review

The [title audit](pt-br.tsv) covers 4,621 local page IDs in 20 review batches. It records actual titles, HTML changes, evidence and pending suggestions. The input sources are the [Brazilian Portuguese community wiki](https://elden-ring-pt-br.fandom.com/pt-br/wiki/Elden_Ring_Wiki) and the English and Brazilian Portuguese message tables in [elden-ring-data/msg](https://github.com/elden-ring-data/msg/tree/4bbba478e478e9018d0293e0b18cd8cf706199e9). No external article bodies were imported.

Exact matches use normalized English names with a unique Portuguese value. Reviewed names also include derived set names, titles composed from named pieces, and editorial corrections marked EN. Confidence describes the title decision, not an official certification. The Fandom column is a case-insensitive substring check against the collected wikitext before partial phrase edits. It does not validate the translation. Medium and unverified titles can still contain corrected individual terms. Custom link captions are preserved when their English equivalents differ from the linked page name. Uncertain names and general prose still need review, particularly expansion content.

The local edition tool updates text nodes, titles, headings and map labels or descriptions. Coordinates, IDs, section structure, links, attributes and the English edition remain independent of the terminology pass. Rebuild text and semantic indexes together after publishing further corrections.

## Retrieval spot check

[Ten location questions](locations.tsv) were selected to check specific names. The same Portuguese adaptive query, limit five, ran before and after publication. A rank of zero means that none of the first five hits had the expected page ID. These cases do not estimate general search quality. Run `make rag-eval` for the broader benchmark.

Publication compared all English sections and Portuguese markup against the previous database. The rebuild resolved an English alias differently in 158 sections. The published edition retains those original English link targets. Verify them again on future rebuilds.

## Second review of unresolved names

The [second pass](review-2.tsv) covers all 1,693 previously unverified or medium-confidence titles. It revised 1,176 titles. Terminology changes touched 3,154 Portuguese article bodies and headings and 546 marker records. The full audit keeps the first-pass confidence and reference columns for historical context. Use the two second-pass columns when present.

| Evidence | Count | Meaning |
| --- | ---: | --- |
| game | 163 | Game text identifiers or publisher references, sometimes adapted to the page category or plural |
| community | 877 | Brazilian Portuguese guides and community catalogs, including [Estus](https://estus.com.br/wiki/elden-ring), [Elden Ring Helper](https://eldenring-helper.woofy.blog/pt-BR/) and [Guidelight](https://guidelight.projektai777.eu/pt-BR/guides/elden-ring/quality/) |
| editorial | 613 | Editorial wording for a guide, category, build or composite title. The reference can support just the underlying term. |
| provisional | 40 | No independent confirmation of the full Portuguese label. Includes cut items and Tarnished Pack equipment. |

The original name remains searchable in the English edition. Only names and local terminology were reconciled. This review does not certify the entire translation or the accuracy of the source articles. The [expansion spot check](expansion.tsv) uses the same ranking convention as the first pass.

### Portuguese retrieval comparison

The expansion sample placed the expected page first in 3 of 10 cases before and 10 of 10 after. The larger local benchmark measures expected sections within the first five hits. It does not evaluate spoken answers.

| Search mode | First edition | Second edition |
| --- | ---: | ---: |
| adaptive | 57/60 | 57/60 |
| hybrid | 52/60 | 53/60 |
| lexical | 41/60 | 41/60 |
| links | 46/60 | 47/60 |
| rerank | 56/60 | 57/60 |
| strict | 0/60 | 0/60 |
| vector | 29/60 | 28/60 |
