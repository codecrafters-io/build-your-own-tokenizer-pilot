In this stage, you'll add support for the `encode_ordinary` command and encode text the way GPT-2 does.

### Splitting Text Into Pieces

So far, you've merged the bytes of a single piece. Running BPE on a whole text would let merges cross word boundaries. The vocabulary would fill up with tokens like `dog.`, `dog!` and `dog?`, one for each way a word meets punctuation.

So tiktoken splits text into pieces first, with a [regular expression](https://en.wikipedia.org/wiki/Regular_expression) called the split pattern. It runs BPE on each piece and joins the ids. Merges never cross from one piece to the next. This step is often called pre-tokenization.

Each encoding has its own split pattern and vocabulary. The `r50k_base` encoding uses GPT-2's pattern, from tiktoken's [`openai_public.py`](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py):

```
'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s
```

Its alternatives are tried in order at each position:

- `'(?:[sdmt]|ll|ve|re)` matches a contraction, such as `'s` or `'ll`.
- ` ?\p{L}++` matches a run of letters, with an optional leading space. `\p{L}` is any Unicode letter, so `é` counts.
- ` ?\p{N}++` matches a run of numbers, with an optional leading space. `\p{N}` is any Unicode number character, such as `3` or `½`.
- ` ?[^\s\p{L}\p{N}]++` matches a run of other characters, such as punctuation.
- `\s++$` matches whitespace at the end of the text.
- `\s+(?!\S)` matches a run of whitespace, leaving out its last character when a word follows.
- `\s` matches any single whitespace character that's left.

For example, `dog. I'll pay 300!` splits into these pieces:

```
dog | . | ␣I | 'll | ␣pay | ␣300 | !
```

Notice that each word takes the space before it, shown as `␣`. With runs of spaces, the `(?!\S)` lookahead leaves the last space for the next word. So `dog  cat   ` splits into `dog`, `␣`, `␣cat`, and `␣␣␣` at the end.

### The `encode_ordinary` Command

tiktoken's [`encode_ordinary`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method encodes text with no special handling. Your program will:

1. Find every match of the split pattern in the text, in order.
2. Encode each piece as UTF-8 and run your BPE merge on it.
3. Print all the ids, separated by spaces.

```bash
$ ./your_program.sh r50k_base encode_ordinary "hello world"
31373 995
```

{{#lang_is_python}}
Python's built-in `re` module doesn't support `\p{L}`. The starter already depends on the [`regex`](https://pypi.org/project/regex/) package, which supports the whole pattern.
{{/lang_is_python}}
{{#lang_is_go}}
Go's `regexp` package doesn't support lookahead such as `(?!\S)`. The starter's `go.mod` already includes [`regexp2`](https://github.com/dlclark/regexp2), which does. You could also write the splitter by hand.
{{/lang_is_go}}

### Tests

The tester will write the real `r50k_base.tiktoken` file. It will then run your program with two words:

```bash
$ ./your_program.sh r50k_base encode_ordinary "hello world"
```

It will expect `31373 995`. Next, it will send text with punctuation, contractions, digits and newlines, such as `Train, we're cat 452 window!?`. It will also send words separated by runs of spaces, with spaces at the end, and words with letters outside ASCII, such as `fiancée`.

The tester will verify that:

- Your program exits with code `0`.
- It prints the same ids, in the same order, as tiktoken's `r50k_base` encoding.

### Notes

- If your regex library doesn't support possessive quantifiers such as `++`, a plain `+` matches the same pieces with this pattern.
