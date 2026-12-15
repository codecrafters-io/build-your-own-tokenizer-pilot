In this stage, you'll implement byte-pair encoding, the merge loop that turns a piece of text into token ids.

### Byte-Pair Encoding

[Byte-pair encoding](https://en.wikipedia.org/wiki/Byte_pair_encoding) (BPE) is a way to build tokens from bytes by merging neighbours. Looking up a token only works when the whole text is one token. BPE handles any text, because every single byte is a token, and common byte sequences merge into longer tokens.

In tiktoken, a token's rank is also its merge priority. Starting from single bytes, tiktoken repeatedly merges the adjacent pair whose joined bytes form the token with the lowest rank. It stops when no adjacent pair joins into a token.

For example, take a vocabulary with all 256 single bytes and two more tokens, `hb` with rank `256` and `ch` with rank `257`. Here's how `chb` is encoded:

```
c  h  b     # start from single bytes
            # pairs: ch (rank 257), hb (rank 256)
c  hb       # hb has the lower rank, so it merges first
            # pairs: chb (not a token)
            # done: c, hb
```

Notice that `ch` comes first in the text, but `hb` wins. A tokenizer that grabs the longest token from the left would give `ch`, `b` instead.

### Ties and Whole Pieces

Ranks are unique, so a tie only happens when the same pair appears twice. tiktoken then merges the leftmost one. For example, with `qq` in the vocabulary, `qqq` becomes `qq`, `q`, not `q`, `qq`.

tiktoken also takes a shortcut before merging. If the whole piece is a token, it returns that token, even when the merges wouldn't build it. For example, if `owyte` is a token but `ow`, `wy`, `yt` and `te` aren't, `owyte` is still one token. Tutorials based on [minbpe](https://github.com/karpathy/minbpe) skip this check, but tiktoken makes it.

### The `_encode_single_piece` Command

tiktoken's private [`_encode_single_piece`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method runs this merge on one piece of bytes. Its core is `byte_pair_merge` in [`src/lib.rs`](https://github.com/openai/tiktoken/blob/main/src/lib.rs).

Your program will:

1. Encode the text argument as UTF-8.
2. If the whole piece is a token, print its rank and stop.
3. Otherwise, split the piece into single bytes.
4. Find the adjacent pair whose joined bytes have the lowest rank, taking the leftmost on a tie.
5. Merge that pair into one part, and repeat from step 4.
6. When no adjacent pair joins into a token, print the rank of each part, separated by spaces.

For this stage, you only need to merge one piece. We'll get to splitting text into pieces in later stages.

### Tests

The tester will write a vocabulary file with all 256 single bytes and a few longer tokens:

```
Writing fjord_base.tiktoken: all 256 single bytes (ranks 0-255, shuffled) and these 4 tokens:
  aGI= 256  # b"hb"
  Y2g= 257  # b"ch"
  cXE= 258  # b"qq"
  b3d5dGU= 259  # b"owyte"
```

It will then run your program on a piece where the lower-ranked pair comes second:

```bash
$ ./your_program.sh fjord_base _encode_single_piece chb
```

Next, it will send a piece with a tie, such as `qqq`, and a piece that is itself a token, such as `owyte`. The letters are random.

Next, it will train a vocabulary on random words and send pieces built from them, such as `texthoney`. Each needs several merges.

The tester will verify that:

- Your program exits with code `0`.
- It prints the same ids, in the same order, as tiktoken's merge.

### Notes

- A single byte's rank isn't its byte value. In `r50k_base`, for example, `!` has rank `0`, not `33`. Always look up ranks in the vocabulary.
- tiktoken's [`_educational.py`](https://github.com/openai/tiktoken/blob/main/tiktoken/_educational.py) has a readable version of this loop.
