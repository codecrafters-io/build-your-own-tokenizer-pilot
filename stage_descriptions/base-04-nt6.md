In this stage, you'll handle token ids whose bytes aren't valid UTF-8 in `decode`, the way tiktoken does.

### Broken UTF-8

So far, the ids you decoded always joined into valid [UTF-8](https://en.wikipedia.org/wiki/UTF-8). That isn't true of every list of ids. A language model writes one token at a time, so its output can stop halfway through a character.

tiktoken's `decode` doesn't fail on these bytes. By default it decodes with `errors="replace"`, which puts the [replacement character](https://en.wikipedia.org/wiki/Specials_(Unicode_block)#Replacement_character) `�` (U+FFFD) in place of each broken part. That way, any list of ids decodes to some text.

### How UTF-8 Sequences Work

The first byte of a character says how many bytes it has:

| First byte | Bits | Length |
| --- | --- | --- |
| `00` to `7f` | `0xxxxxxx` | 1 byte |
| `c2` to `df` | `110xxxxx` | 2 bytes |
| `e0` to `ef` | `1110xxxx` | 3 bytes |
| `f0` to `f4` | `11110xxx` | 4 bytes |

Every byte after the first is a continuation byte, from `80` to `bf` (`10xxxxxx`). For example, `€` is `\xe2\x82\xac`: a 3-byte first byte, then two continuation bytes.

A few first bytes allow only a narrower range for the second byte:

- After `e0`, the second byte must be `a0` to `bf`.
- After `ed`, it must be `80` to `9f`.
- After `f0`, it must be `90` to `bf`.
- After `f4`, it must be `80` to `8f`.

These rules stop one character from having two encodings, and keep out values that aren't characters. For example, `\xe0\x80` is two broken bytes, not the start of a character.

### One `�` for Each Broken Part

Python's decoder reads bytes from left to right. When a character is broken, it replaces its maximal subpart with one `�` and carries on. A maximal subpart is the longest run of bytes that could still have started a valid character.

For example, here's what `decode` gives for three byte strings, with the broken bytes marked:

```
b"split green\xe2\x82"        ->  split green�     # cut off at the end
b"table\xa9 maple"            ->  table� maple     # a stray continuation byte
b"text\xe2\x82\xf0\x9f token" ->  text�� token     # two cut-off characters
```

Notice that the last one has two `�`, not one for the whole run and not one per byte. `\xe2\x82` is a valid start of a 3-byte character, and it ends when `\xf0` arrives, since `\xf0` isn't a continuation byte. Then `\xf0\x9f` starts a 4-byte character and ends at the space.

Your program will decode the joined bytes like this:

1. A byte from `00` to `7f` is a character on its own.
2. A first byte from the table starts a longer character. Each byte after it must be in its allowed range: the narrower range for the second byte when the first byte has one, and `80` to `bf` otherwise. If all the bytes fit, keep the character.
3. If a byte doesn't fit, or the bytes run out, replace the first byte and the bytes that did fit with one `�`. Carry on from the byte that didn't fit.
4. Any other byte, such as a stray continuation byte or `c0`, becomes one `�`.

{{#lang_is_python}}
Python's [`bytes.decode("utf-8", errors="replace")`](https://docs.python.org/3/library/stdtypes.html#bytes.decode) follows these rules exactly.
{{/lang_is_python}}
{{#lang_is_go}}
Go's standard library doesn't follow these rules. [`strings.ToValidUTF8`](https://pkg.go.dev/strings#ToValidUTF8) replaces a whole run of bad bytes with the string you pass it, such as one `�`, and [`utf8.DecodeRune`](https://pkg.go.dev/unicode/utf8#DecodeRune) reports each bad byte separately. You'll write this loop yourself.
{{/lang_is_go}}

### Tests

The tester will write a vocabulary file with a random name, holding words and the halves of a 2-byte, a 3-byte and a 4-byte character. It will then run `decode` with ids that end partway through a 3-byte character:

```bash
$ ./your_program.sh kestrel_mini decode 7 6 4
```

Next, it will send a stray continuation byte between two words, then two incomplete sequences in a row. It will also send a random mix of whole and cut characters.

The tester will verify that:

- Your program exits with code `0`.
- Stdout holds exactly the text Python's `errors="replace"` gives, with each `�` written as its UTF-8 bytes `\xef\xbf\xbd`.
- Nothing is written after the text, not even a newline.

### Notes

- The allowed byte ranges come from the UTF-8 syntax in [RFC 3629](https://www.rfc-editor.org/rfc/rfc3629#section-4). The one-`�`-per-subpart rule is the practice the [Unicode Standard](https://www.unicode.org/versions/Unicode15.0.0/ch03.pdf) recommends in its section on U+FFFD substitution.
