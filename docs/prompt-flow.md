# From prompt to response

[Text chat](#text-chat) · [Local retrieval](#local-retrieval) · [Voice chat](#voice-chat) · [Source verification](#source-verification)

Text chat checks citations before returning an answer. Voice can start speaking while the local search is still running. Both paths use the same SQLite wiki.

## Text chat

A request to `wiki.ask` follows the main column downward. Each arrow to the right ends the request.

```text
┌───────────────────────────────────┐
│           User question           │
│     Where can I find Reduvia?     │
│         Language: English         │
└─────────────────┬─────────────────┘
                  │
                  ▼
┌─────────────────┴─────────────────┐
│           Go · wiki.ask           │
│       Search the local wiki       │
│  Check sources and remove repeats │
└─────────────────┬─────────────────┘
                  │
                  ▼
┌─────────────────┴─────────────────┐         ┌─────────────────────────────┐
│     Is there usable evidence?     ├── No ──▶│         insufficient        │
└─────────────────┬─────────────────┘         └─────────────────────────────┘
                  │ Yes
                  ▼
┌─────────────────┴─────────────────┐
│      Go · Assemble the prompt     │
│         Original question         │
│    Up to five numbered passages   │
└─────────────────┬─────────────────┘
                  │
                  ▼
┌─────────────────┴─────────────────┐         ┌─────────────────────────────┐
│      Codex · Generate claims      │         │         unavailable         │
│  Each claim includes a source ID  ├ Error ─▶│   Codex could not complete  │
│      and a verbatim quotation     │         │         the request         │
└─────────────────┬─────────────────┘         └─────────────────────────────┘
                  │
                  ▼
┌─────────────────┴─────────────────┐         ┌─────────────────────────────┐
│      Go · Verify every claim      ├─ Fail ─▶│         insufficient        │
└─────────────────┬─────────────────┘         └─────────────────────────────┘
                  │ Pass
                  ▼
┌─────────────────┴─────────────────┐
│             supported             │
│      One to three statements      │
│      with matching citations      │
└───────────────────────────────────┘
```

Go can look up additional passages for specific game mechanics. Personal save questions and requests without eligible evidence stop before generation. After the initial search, evidence selection and generation share a 90-second timeout. Cancellation and timeout errors propagate to the caller.

## Local retrieval

`wiki.search` returns ranked evidence without calling Codex. Portuguese text defaults to adaptive search. English text and voice default to hybrid search. The two columns show how each method contributes to the ranking.

```text
           ┌─────────────────────────────────────────────────────┐
           │               Go · Interpret the query              │
           │       Identify the language, names and aliases      │
           │         Apply the requested category filter         │
           └──────────────────────────┬──────────────────────────┘
                 ┌────────────────────┴────────────────────┐
                 ▼                                         ▼
┌────────────────┴────────────────┐       ┌────────────────┴────────────────┐
│          Lexical search         │       │         Semantic search         │
│           SQLite FTS5           │       │  Tokenizer · Split the question │
│  Match titles, names and terms  │       │          into token IDs         │
└────────────────┬────────────────┘       └────────────────┬────────────────┘
                 │                                         │
                 ▼                                         ▼
┌────────────────┴────────────────┐       ┌────────────────┴────────────────┐
│      Find matching passages     │       │     E5 Small · ONNX Runtime     │
│   Rank text matches with BM25   │       │    Pool and normalize vectors   │
│    Consider relevant headings   │       │   384 values per query window   │
└────────────────┬────────────────┘       └────────────────┬────────────────┘
                 │                                         │
                 ▼                                         ▼
┌────────────────┴────────────────┐       ┌────────────────┴────────────────┐
│        Lexical candidates       │       │     NumPy · Compare vectors     │
│    Keep the matching page IDs   │       │   Score query vectors against   │
│         and section IDs         │       │  cached SQLite passage vectors  │
└────────────────┬────────────────┘       └────────────────┬────────────────┘
                 └────────────────────┬────────────────────┘
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │         Go · Combine rankings by section ID         │
           │       Keep up to 30 unique sections per method      │
           │      Add rank scores for sections found by both     │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │                Return ranked passages               │
           │  Include the build, language, page and section IDs, │
           │             source revision and excerpt             │
           └─────────────────────────────────────────────────────┘
```

**Adaptive shortcut.** Go tries lexical search first. It can skip the model when one entity matches, the leading result belongs to that entity, the heading fits the request and the query has no conjunction. Ambiguous names can stop retrieval for clarification.

**Hybrid ranking.** Each list contributes `1 / (60 + rank)` per distinct section, starting at rank 1. For example, a section ranked first in text search and third in vector search receives `1/61 + 1/63` before optional adjustments. If vector search fails, Go returns lexical results with a warning.

**Stored vectors.** The [wiki build](wiki-edition.md) computes passage vectors ahead of time. The worker loads them by language from `wiki.sqlite`. At query time the model encodes only the question.

## Voice chat

See [Melina configuration](../src/core/ai/melina/README.md) for the prompt sources and tool selection rules.

`voice.start` opens a call after explicit user action. The default language is Brazilian Portuguese. The two paths below can overlap in time.

```text
           ┌─────────────────────────────────────────────────────┐
           │             Microphone · Spoken question            │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │               Codex · Realtime session              │
           │              Receive speech over WebRTC             │
           │         Produce audio and transcript events         │
           └──────────────────────────┬──────────────────────────┘
                 ┌────────────────────┴────────────────────┐
                 ▼                                         ▼
┌────────────────┴────────────────┐       ┌────────────────┴────────────────┐
│            Audio path           │       │           Context path          │
│     Stream the spoken reply     │       │    Go receives the completed    │
│    as audio becomes available   │       │         user transcript         │
└────────────────┬────────────────┘       └────────────────┬────────────────┘
                 │                                         │
                 ▼                                         ▼
┌────────────────┴────────────────┐       ┌────────────────┴────────────────┐
│         Device playback         │       │      Go · Local wiki search     │
│   The user can hear the reply   │       │       Up to four passages       │
│    before retrieval finishes    │       │    Four-second lookup timeout   │
└─────────────────────────────────┘       └────────────────┬────────────────┘
                                                           │
                                                           ▼
                                          ┌────────────────┴────────────────┐
                                          │  Return context to the session  │
                                          │  Expose related sources through │
                                          │           voice.state           │
                                          └─────────────────────────────────┘
```

Typed follow-ups through `voice.send` trigger a lookup before Go forwards the message. The realtime thread can also request a lookup with `wiki_search`. Related sources may arrive after speech starts, so they cannot certify what the user heard. See [voice session behavior](voice.md).

## Source verification

For each statement returned by Codex, Go checks the following conditions in order. A single failed check rejects the entire set of claims.

```text
           ┌─────────────────────────────────────────────────────┐
           │                 Source and quotation                │
           │ Does the source number identify a supplied passage? │
           │     Does the exact quote appear in that passage?    │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │                       Numbers                       │
           │        Does the quotation contain each number       │
           │                used in the statement?               │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │                   Local reference                   │
           │  Can Go reopen the cited section in the same build  │
           │            and confirm the page revision?           │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │               Portuguese evidence only              │
           │     Do the English and Portuguese sections agree    │
           │         on the revision and numeric values?         │
           └──────────────────────────┬──────────────────────────┘
                                      │
                                      ▼
           ┌──────────────────────────┴──────────────────────────┐
           │     Return the statement and its quoted evidence    │
           └─────────────────────────────────────────────────────┘
```

These checks make the evidence traceable. They cannot establish that a statement interprets the quotation correctly. Use `wiki.section` to inspect the surrounding text. See [wiki search and Codex answers](hybrid-rag.md) for settings and [the SQLite schema](wiki-discovery.md) for source relationships.
