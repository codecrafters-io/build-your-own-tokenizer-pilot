In this stage, you'll add tiktoken's check that makes `encode` refuse disallowed special token text.

### Disallowed Special Tokens

So far, `encode` has turned special token text into special tokens whenever you allowed them all. Text often comes from users, though. If a user's message contains `<|endoftext|>` and it becomes token `100257`, the user can fake the end of a document. This is a kind of [prompt injection](https://en.wikipedia.org/wiki/Prompt_injection).

So tiktoken's [`encode`](https://github.com/openai/tiktoken/blob/main/tiktoken/core.py) checks the text by default. Its `disallowed_special` argument defaults to `"all"`, which means every special token that isn't allowed. If the text holds any disallowed special token, tiktoken raises a `ValueError` whose message starts like this:

```
Encountered text corresponding to disallowed special token '<|endoftext|>'.
```

Your program takes two flags, after the text:

- `--allowed_special=all` allows every special token, as in earlier stages. `--allowed_special=<|fim_prefix|>` allows just that one.
- `--disallowed_special=` with nothing after the `=` turns the check off. Special token text that isn't allowed is then encoded as ordinary text.

For example:

```bash
# No flags: every special token is disallowed
$ ./your_program.sh cl100k_base encode "hi <|endoftext|>"
Encountered text corresponding to disallowed special token '<|endoftext|>'.

# Only <|fim_prefix|> is allowed
$ ./your_program.sh cl100k_base encode "paper<|fim_prefix|> market" "--allowed_special=<|fim_prefix|>"
19716 100258 3157

# The check is off, so <|endoftext|> is ordinary text
$ ./your_program.sh cl100k_base encode "garden <|endoftext|>" --disallowed_special=
70 8506 83739 8862 728 428 91 29
```

Your program will:

1. Work out the allowed special tokens from `--allowed_special`. With no flag, none are allowed.
2. Work out the disallowed ones: every other special token, unless `--disallowed_special=` turns the check off.
3. If the text contains a disallowed special token, print the error above to stderr, with that token in it, and exit with a non-zero code.
4. Otherwise, encode the text as before.

### Tests

The tester will write the real `cl100k_base.tiktoken` file. It will then run `encode` with no flags on text holding `<|endoftext|>`:

```bash
$ ./your_program.sh cl100k_base encode "hi <|endoftext|>"
```

Next, it will allow only `<|fim_prefix|>` on text that holds both `<|fim_prefix|>` and `<|endoftext|>`. It will then allow only `<|fim_prefix|>` on text that holds only `<|fim_prefix|>`. Finally, it will pass `--disallowed_special=` on text holding `<|endoftext|>`.

The tester will verify that:

- When a disallowed special token is in the text, your program exits with a non-zero code. Its stderr contains `Encountered text corresponding to disallowed special token '<|endoftext|>'`.
- When only `<|fim_prefix|>` is allowed and the text holds only it, the ids match tiktoken's.
- With `--disallowed_special=`, the ids match `encode_ordinary` on the same text.

### Notes

- Quote `--allowed_special=<|fim_prefix|>` in your shell, since `<` and `|` are special characters there.
