In this stage, you'll add support for the `decode_single_token_bytes` command, which prints the bytes of one token.

### Tokens Are Bytes

A token in tiktoken is a sequence of bytes, not a piece of text. Most tokens hold the [UTF-8](https://en.wikipedia.org/wiki/UTF-8) bytes of a word or part of a word, often with a leading space. Some hold only part of a character. Working on bytes lets tiktoken encode any text at all, with no "unknown" token.

For example, here are three lines of `r50k_base.tiktoken`, the vocabulary GPT-2 uses, with each token's bytes after the `#`:

```
aGVsbG8= 31373    # b"hello"
IHdvcmxk 995      # b" world"
5L0= 19526        # b"\xe4\xbd"
```

Notice that `\xe4\xbd` isn't text on its own. It's the first two of the three bytes of `你`.

### The `decode_single_token_bytes` Command

tiktoken's [`decode_single_token_bytes`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method takes a token id and returns that token's bytes. Your program will do the same:

1. Read the vocabulary and [base64](https://en.wikipedia.org/wiki/Base64)-decode each token.
2. Build a map from each rank to its token's bytes.
3. Look up the id and write its bytes to stdout exactly as they are, with no newline after them.

For example, piping the output to `od -c` shows every byte, including the leading space:

```bash
$ ./your_program.sh r50k_base decode_single_token_bytes 995 | od -c
0000000       w   o   r   l   d
0000006
```

{{#lang_is_python}}
Python's `print()` encodes text and adds a newline, so it can't write raw bytes. Use [`sys.stdout.buffer.write()`](https://docs.python.org/3/library/sys.html#sys.stdout) instead, which writes a `bytes` object as it is.
{{/lang_is_python}}
{{#lang_is_go}}
[`os.Stdout.Write()`](https://pkg.go.dev/os#File.Write) writes a byte slice as it is. Avoid `fmt.Println`, which adds a newline.
{{/lang_is_go}}

For this stage, you only need to print one token's bytes. We'll get to turning several tokens into text in later stages.

### Tests

The tester will write a vocabulary file with a random name, such as `heron_test.tiktoken`. It holds a few words, a few words with a leading space, and the two halves of a 3-byte character:

```
5L0= 0          # b"\xe4\xbd"
oA== 3          # b"\xa0"
IHBpZWNl 4      # b" piece"
cmFuaw== 9      # b"rank"
...
```

It will then run your program with the id of a word token:

```bash
$ ./your_program.sh heron_test decode_single_token_bytes 9
```

Next, it will do the same for a token with a leading space, such as ` piece`, and for a token that isn't valid UTF-8 on its own, such as `\xe4\xbd`.

The tester will verify that:

- Your program exits with code `0`.
- Stdout holds exactly the token's bytes, with nothing before or after them, not even a newline.

### Notes

- Ranks in the file skip some numbers, so use the rank written on each line, not the line number.
- A token's bytes can start or end with a space, so don't strip them.
