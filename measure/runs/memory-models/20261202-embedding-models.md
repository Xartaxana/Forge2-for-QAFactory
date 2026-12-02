# Embedding models for the meaning entry of the project memory, 01-02.12.2026

Records W-274 (look at other models), W-280, W-288 (retry the last model, delete the losers and their traces), L-86.

## How it was counted

- Command: `C:/QAFactory/memory-archive/venv/Scripts/python -B tools/measure/compare_models.py [model name part ...]`, run in `C:/QAFactory/memory-archive` (the tool lives outside git, with the memory store).
- Corpus: the pieces of the memory index that hold owner words, decisions and work-list records plus a sample of chat pieces; 14 questions in Russian, each with one right record id.
- `top1`, `top5`: questions whose right record is first, or among the first five. `mrr`: mean of 1/rank. `margin`: mean score gap between the right record and the best wrong one. `worst`: the deepest rank of a right record (read from the `misses` list of the run's output line).
- Speed is pieces per second on this machine's CPU; the last Jina run shared the CPU with a pre-push check for about two minutes of its 45.
- The run logs (`index/model-compare*.log`, `index/model-test.log`) were deleted after this table was written (W-288); the lines below are copied from them.

## First corpus: 1192 pieces, mean 916 characters (the index before its rebuild)

| model | top1 | top5 | mrr | margin | pieces/s | dim | load |
|---|---|---|---|---|---|---|---|
| sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2 | 7/14 | 8/14 | 0.55 | -0.03 | 7.5 | 384 | 2 s |
| sentence-transformers/paraphrase-multilingual-mpnet-base-v2 | 6/14 | 7/14 | 0.48 | -0.08 | 1.4 | 768 | 52 s |
| intfloat/multilingual-e5-large | 7/14 | 10/14 | 0.61 | -0.01 | 0.6 | 1024 | 49 s |
| Qwen/Qwen3-Embedding-0.6B-Q | 6/14 | 7/14 | 0.48 | -0.04 | 0.3 | 1024 | 32 s |
| google/embeddinggemma-300m | 6/14 | 14/14 | 0.66 | +0.02 | 1.0 | 768 | 2 s |

## Second corpus: 1216 pieces, mean 878 characters (the index rebuilt 02.12.2026 00:46)

| model | top1 | top5 | mrr | margin | pieces/s | dim | worst | misses (id:rank) |
|---|---|---|---|---|---|---|---|---|
| google/embeddinggemma-300m | 5/14 | 13/14 | 0.62 | +0.02 | 1.3 | 768 | 7 | W-92:4 W-101:2 W-252:2 W-228:2 W-263:7 W-265:4 D-19:2 D-31:2 D-4:2 |
| jinaai/jina-embeddings-v3 | 8/14 | 12/14 | 0.68 | +0.01 | 0.4 | 1024 | 85 | W-252:85 W-228:2 W-263:21 W-265:4 D-19:2 D-31:5 |

Jina did not finish this corpus within 45 minutes when run together with Gemma; run alone it took about 45 minutes.

## Choice

`google/embeddinggemma-300m` stays (decided by the Lead, 02.12.2026; the owner may reverse it).

- In the memory command the meaning search is only the entry: the best 50 pieces by meaning are fused with the best 50 by words, and the traversal and the verdict do the rest. What the entry needs is that the right piece is inside the 50, not that it is first. Gemma's deepest right answer stands at rank 7; Jina leaves one at rank 85, outside the entry, and one at 21.
- Jina is first-answer-right on 8 of 14 against 5 of 14. On 14 questions a gap of three is small, and it is the measure that matters less here.
- Jina is about three times slower: the whole index (52,619 pieces at the rebuild) is about 11 hours for Gemma and about 36 hours for Jina (estimate from the speeds above, not verified).
- Reversing the choice costs a new download of the model (2.2 GB) and a full recount.
