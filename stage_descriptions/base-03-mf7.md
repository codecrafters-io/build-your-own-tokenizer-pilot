In this stage, you'll add support for the `decode` command, which turns a list of token ids back into text.

### Decoding Tokens to Text

So far, you've printed the bytes of one token. tiktoken's [`decode`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method takes a list of ids, joins their bytes in order, and decodes the result as [UTF-8](https://en.wikipedia.org/wiki/UTF-8) text.

For example, with tokens `green`, ` tiger` and ` lemon`, decoding their ids gives `green tiger lemon`. Notice that the spaces come from the tokens themselves. Nothing goes between the tokens.

### Characters Split Across Tokens

UTF-8 stores each character as one to four bytes. An ASCII letter takes one byte, `ø` takes two (`\xc3\xb8`), and `世` takes three (`\xe4\xb8\x96`). A token can end partway through a character, so one character's bytes can be spread over two tokens.

For example, this vocabulary cuts `ø` and `世` across two tokens each:

```
lg== 0          # b"\x96"
uA== 3          # b"\xb8"
ww== 4          # b"\xc3"
IHRva2Vu 5      # b" token"
5Lg= 8          # b"\xe4\xb8"
c3Rvcm0= 9      # b"storm"
```

```bash
$ ./your_program.sh basil_mini decode 9 4 3 5 8 0
stormø token世
```

Notice that neither `\xc3` nor `\xb8` is valid UTF-8 on its own. Decoding each token separately would break the character, so join all the bytes first and decode once.

Your program will:

1. Look up the bytes of each id.
2. Join them in order, with nothing between them.
3. Decode the result as UTF-8 and write the text to stdout as UTF-8 bytes, with no newline after it.

For this stage, the ids you're given always join into valid UTF-8. We'll get to bytes that don't form valid text in later stages.

### Tests

The tester will write a vocabulary file with a random name, holding words, words with a leading space, and the halves of a 2-byte and a 3-byte character. It will then run your program with the ids of ASCII words:

```bash
$ ./your_program.sh basil_mini decode 13 10 1
```

Next, it will send ids whose bytes join into multi-byte characters, such as `9 4 3 5 8 0` above.

The tester will verify that:

- Your program exits with code `0`.
- Stdout holds exactly the decoded text, such as `green tiger lemon`, with no newline or separator added.

### Notes

- As in earlier stages, write raw bytes to stdout. A newline after the text fails the test.
