In this stage, you'll add the `cl100k_base` encoding and encode text the way GPT-4 does.

### The GPT-4 Pattern

So far, you've encoded text with `r50k_base`, GPT-2's encoding. `cl100k_base` is the encoding of GPT-4 and GPT-3.5 Turbo. It has its own vocabulary of about 100,000 tokens, and its own split pattern, from tiktoken's [`openai_public.py`](https://github.com/openai/tiktoken/blob/main/tiktoken_ext/openai_public.py):

```
'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s
```

The encoding name picks both the file and the pattern. Your BPE merge stays the same.

### How It Differs From GPT-2's

Here's how the two patterns split the same text, with spaces shown as `␣`:

| Text | `r50k_base` | `cl100k_base` |
| --- | --- | --- |
| `I'LL` | `I` `'` `LL` | `I` `'LL` |
| `pay 1234567` | `pay` `␣1234567` | `pay` `␣` `123` `456` `7` |
| `dog␣\ncat` | `dog` `␣` `\n` `cat` | `dog` `␣\n` `cat` |
| `"dog"` | `"` `dog` `"` | `"dog` `"` |

Notice each difference:

- `(?i:...)` matches contractions in any case, so `'LL` is one piece.
- `\p{N}{1,3}+` splits a run of number characters, such as digits, into groups of at most three, and a number no longer takes the space before it.
- `\s*[\r\n]` keeps whitespace that ends in a newline together, apart from the next word. Punctuation also takes the newlines after it, through `[\r\n]*+`.
- A run of letters can take one leading character that isn't a letter, number or newline, such as a space or `"`.

For example:

```bash
$ ./your_program.sh cl100k_base encode_ordinary "hello world"
15339 1917
```

{{#lang_is_python}}
The [`regex`](https://pypi.org/project/regex/) package supports `(?i:...)` and possessive quantifiers, so the pattern works as it is.
{{/lang_is_python}}
{{#lang_is_go}}
[`regexp2`](https://github.com/dlclark/regexp2) supports `(?i:...)` and lookahead. You could also extend a hand-written splitter with these rules.
{{/lang_is_go}}

### Tests

The tester will write the real `cl100k_base.tiktoken` file. It will then run your program with two words:

```bash
$ ./your_program.sh cl100k_base encode_ordinary "hello world"
```

It will expect `15339 1917`. Next, it will send text with long numbers and capitalized contractions, such as `Light: HE'S book 1755269`. It will then send `today\n  \n` and expect `31213 14211`. It will also send words separated by mixed newlines, spaces and tabs, such as `music\n  book  \nriver`.

The tester will verify that:

- Your program exits with code `0`.
- It prints the same ids, in the same order, as tiktoken's `cl100k_base` encoding.

### Notes

- Keep `r50k_base` working. Choose the pattern from the encoding name.
- If your regex library doesn't support possessive quantifiers such as `?+` and `++`, plain `?` and `+` match the same pieces with this pattern.
