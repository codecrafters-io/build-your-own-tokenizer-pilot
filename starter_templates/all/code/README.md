This is a starting point for {{language_name}} solutions to the
["Build Your Own Tokenizer" Challenge](https://codecrafters.io/challenges/tokenizer-pilot).

The learner's program is a command-line tiktoken. Run as
`./your_program.sh <encoding> <command> [args]`, it loads `<encoding>.tiktoken`
from the working directory. It prints `n_vocab`, decodes token ids to bytes and
to text, replacing broken UTF-8 the way tiktoken does, and looks up single
tokens. It encodes text with byte-pair merging after splitting it with the
`r50k_base` (GPT-2) or `cl100k_base` (GPT-4) pattern, and handles special tokens
with tiktoken's `allowed_special` and `disallowed_special` rules. For these two
encodings its ids match tiktoken's exactly.

**Note**: If you're viewing this repo on GitHub, head over to
[codecrafters.io](https://codecrafters.io) to try the challenge.

# Passing the first stage

The entry point for your program is in `{{ user_editable_file }}`. Study and
uncomment the relevant code, and then run the command below to execute the tests
on our servers:

```sh
codecrafters submit
```

That's all!

# Stage 2 & beyond

Note: This section is for stages 2 and beyond.

1. Ensure you have `{{ required_executable }}` installed locally
1. Run `./your_program.sh` to run your program, which is implemented in
   `{{ user_editable_file }}`.{{# language_is_rust }} This command compiles your
   Rust project, so it might be slow the first time you run it. Subsequent runs
   will be fast.{{/ language_is_rust}}
1. Run `codecrafters submit` to submit your solution to CodeCrafters. Test
   output will be streamed to your terminal.
