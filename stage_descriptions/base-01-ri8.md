Language models don't read text. They read token ids, and a tokenizer like OpenAI's [tiktoken](https://github.com/openai/tiktoken) turns text into those ids and back. tiktoken stores each vocabulary in a `.tiktoken` file, where each line holds a token's bytes in [base64](https://en.wikipedia.org/wiki/Base64), then its rank, which is also its id.

In this stage, you'll implement `./your_program.sh <encoding> n_vocab`, which prints `n_vocab`: the highest rank in `<encoding>.tiktoken`, plus one.
