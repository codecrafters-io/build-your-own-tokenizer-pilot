import base64  # noqa: F401
import sys

import regex

# The split patterns from tiktoken's openai_public.py.
PATTERNS = {
    "r50k_base": r"""'(?:[sdmt]|ll|ve|re)| ?\p{L}++| ?\p{N}++| ?[^\s\p{L}\p{N}]++|\s++$|\s+(?!\S)|\s""",
    "cl100k_base": r"""'(?i:[sdmt]|ll|ve|re)|[^\r\n\p{L}\p{N}]?+\p{L}++|\p{N}{1,3}+| ?[^\s\p{L}\p{N}]++[\r\n]*+|\s++$|\s*[\r\n]|\s+(?!\S)|\s""",
}

SPECIAL_TOKENS = {
    "r50k_base": {"<|endoftext|>": 50256},
    "cl100k_base": {
        "<|endoftext|>": 100257,
        "<|fim_prefix|>": 100258,
        "<|fim_middle|>": 100259,
        "<|fim_suffix|>": 100260,
        "<|endofprompt|>": 100276,
    },
}


def load_ranks(name):
    """Reads <name>.tiktoken: one `<base64 token> <rank>` pair per line."""
    ranks = {}
    with open(f"{name}.tiktoken", "rb") as f:
        for line in f:
            if not line.strip():
                continue
            token, rank = line.split()
            ranks[base64.b64decode(token)] = int(rank)
    return ranks


def encode_single_piece(ranks, piece):
    """Byte-pair merging, as tiktoken's _encode_single_piece does."""
    if piece in ranks:
        return [ranks[piece]]
    parts = [piece[i : i + 1] for i in range(len(piece))]
    while True:
        best = None
        for i in range(len(parts) - 1):
            rank = ranks.get(parts[i] + parts[i + 1])
            if rank is not None and (best is None or rank < best[0]):
                best = (rank, i)
        if best is None:
            break
        i = best[1]
        parts[i : i + 2] = [parts[i] + parts[i + 1]]
    return [ranks[part] for part in parts]


def encode_ordinary(ranks, name, text):
    ids = []
    for piece in regex.findall(PATTERNS[name], text):
        ids.extend(encode_single_piece(ranks, piece.encode("utf-8")))
    return ids


def encode(ranks, name, text, allowed_special, disallowed_special):
    special_tokens = SPECIAL_TOKENS[name]
    if disallowed_special:
        disallowed = regex.search("|".join(regex.escape(t) for t in disallowed_special), text)
        if disallowed:
            print(
                f"Encountered text corresponding to disallowed special token {disallowed.group()!r}.",
                file=sys.stderr,
            )
            sys.exit(1)
    if not allowed_special:
        return encode_ordinary(ranks, name, text)
    ids = []
    start = 0
    for match in regex.finditer("|".join(regex.escape(t) for t in allowed_special), text):
        ids.extend(encode_ordinary(ranks, name, text[start : match.start()]))
        ids.append(special_tokens[match.group()])
        start = match.end()
    ids.extend(encode_ordinary(ranks, name, text[start:]))
    return ids


def print_ids(ids):
    print(" ".join(str(i) for i in ids))


def main():
    name, command, *args = sys.argv[1:]
    ranks = load_ranks(name)
    decoder = {rank: token for token, rank in ranks.items()}

    if command == "n_vocab":
        print_ids([max(ranks.values()) + 1])
    elif command == "decode_single_token_bytes":
        sys.stdout.buffer.write(decoder[int(args[0])])
    elif command == "decode":
        data = b"".join(decoder[int(arg)] for arg in args)
        sys.stdout.buffer.write(data.decode("utf-8", errors="replace").encode("utf-8"))
    elif command == "encode_single_token":
        print_ids([ranks[args[0].encode("utf-8")]])
    elif command == "_encode_single_piece":
        print_ids(encode_single_piece(ranks, args[0].encode("utf-8")))
    elif command == "encode_ordinary":
        print_ids(encode_ordinary(ranks, name, args[0]))
    elif command == "encode":
        text, flags = args[0], args[1:]
        all_special = set(SPECIAL_TOKENS[name])
        allowed_special = set()
        disallowed_special = "all"
        for flag in flags:
            if flag == "--allowed_special=all":
                allowed_special = all_special
            elif flag.startswith("--allowed_special="):
                allowed_special = set(flag.removeprefix("--allowed_special=").split(","))
            elif flag.startswith("--disallowed_special="):
                value = flag.removeprefix("--disallowed_special=")
                disallowed_special = "all" if value == "all" else set(filter(None, value.split(",")))
        if disallowed_special == "all":
            disallowed_special = all_special - allowed_special
        print_ids(encode(ranks, name, text, allowed_special, disallowed_special))
    else:
        print(f"Unknown command: {command}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()
