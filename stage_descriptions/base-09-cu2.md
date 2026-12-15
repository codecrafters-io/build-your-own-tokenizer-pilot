In this stage, you'll add support for the `encode` command and its special tokens, such as `<|endoftext|>`.

### Special Tokens

A special token is a token that marks structure instead of standing for text. For example, `<|endoftext|>` marks where one document ends and the next begins.

Special tokens differ from the tokens you've encoded so far. They aren't in the `.tiktoken` file, and BPE never builds them. tiktoken lists each encoding's special tokens in code, in [`openai_public.py`](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py), with ids above the vocabulary's ranks.

`cl100k_base` has five special tokens:

| Special token | Id |
| --- | --- |
| `<\|endoftext\|>` | `100257` |
| `<\|fim_prefix\|>` | `100258` |
| `<\|fim_middle\|>` | `100259` |
| `<\|fim_suffix\|>` | `100260` |
| `<\|endofprompt\|>` | `100276` |

The `fim` tokens are for fill-in-the-middle, where a model writes the text between a given prefix and suffix. `r50k_base` has only one special token, `<|endoftext|>`, with id `50256`.

### The `encode` Command

tiktoken's [`encode`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method takes an `allowed_special` argument. Special token text that's allowed becomes the special token's id. The text around it is encoded as `encode_ordinary` does. Your program takes this as a flag, and `--allowed_special=all` allows every special token of the encoding.

For example:

```bash
$ ./your_program.sh cl100k_base encode "hello <|endoftext|>" --allowed_special=all
15339 220 100257
$ ./your_program.sh cl100k_base encode_ordinary "hello <|endoftext|>"
15339 83739 8862 728 428 91 29
```

Notice that the space before `<|endoftext|>` becomes its own token, `220`. The text is cut at the special token before it's split, so no piece or merge crosses it. Without special handling, ` <|` and `endoftext` are encoded as ordinary text.

Your program will:

1. Find the next allowed special token in the text.
2. Encode the text before it with `encode_ordinary`.
3. Add the special token's id.
4. Repeat from just after the special token, and encode the rest of the text at the end.

For this stage, you only need `--allowed_special=all`. We'll get to allowing only some special tokens in later stages.

### Tests

The tester will write the real `cl100k_base.tiktoken` file. It will then run your program on text ending in `<|endoftext|>`:

```bash
$ ./your_program.sh cl100k_base encode "hello <|endoftext|>" --allowed_special=all
```

It will expect `15339 220 100257`. Next, it will send random words with `<|fim_prefix|>` and `<|fim_middle|>` between them:

```bash
$ ./your_program.sh cl100k_base encode 'book  <|fim_prefix|>garden music<|fim_middle|> pay!' --allowed_special=all
```

The tester will verify that:

- Your program exits with code `0`.
- Each special token becomes its id, and the text around it gets the same ids as `encode_ordinary`.

### Notes

- The special token ids aren't in the vocabulary file. Write them into your program for each encoding, as tiktoken does.
