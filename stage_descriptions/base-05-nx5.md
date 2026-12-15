In this stage, you'll add support for the `encode_single_token` command, which turns one token's text into its id.

### Looking Up a Token

So far, you've gone from ids to bytes. tiktoken's [`encode_single_token`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) method goes the other way. It takes text that is exactly one token and returns that token's id.

tiktoken keeps its ranks in a map from bytes to rank, which is how the vocabulary file reads. So looking up text means encoding it as UTF-8 first.

For example, with this vocabulary:

```
bGVtb24= 1      # b"lemon"
dGlnZXI= 2      # b"tiger"
Z2xhc3M= 8      # b"glass"
IHBhaXI= 9      # b" pair"
```

```bash
$ ./your_program.sh fjord_test encode_single_token glass
8
$ ./your_program.sh fjord_test encode_single_token ' pair'
9
```

Notice that the quotes keep the leading space in ` pair`. It's part of the token.

Your program will:

1. Encode the text argument as UTF-8.
2. Look up those bytes in a map from bytes to rank.
3. Print the rank, followed by a newline.

### Text That Isn't One Token

When the text isn't exactly one token, tiktoken raises a `KeyError`. Your program should print an error to stderr and exit with a non-zero code.

For example, `lemontiger` isn't a token, even though `lemon` and `tiger` both are. Here, a Python program lets the `KeyError` crash it:

```bash
$ ./your_program.sh fjord_test encode_single_token lemontiger
Traceback (most recent call last):
  ...
KeyError: b'lemontiger'
$ echo $?
1
```

For this stage, you only need to look up whole tokens. We'll get to splitting text into several tokens in later stages.

### Tests

The tester will write a vocabulary file with a random name, holding words and words with a leading space. It will then run your program with the text of a word token:

```bash
$ ./your_program.sh fjord_test encode_single_token glass
```

Next, it will send the text of a token with a leading space, such as `' pair'`. It will also send two word tokens joined together, such as `lemontiger`.

The tester will verify that:

- For a single token, your program exits with code `0` and prints its id, such as `8`.
- For text that isn't one token, your program exits with a non-zero code and writes an error message to stderr.

### Notes

- tiktoken raises a `KeyError`, but your program can word its error message however you like.
