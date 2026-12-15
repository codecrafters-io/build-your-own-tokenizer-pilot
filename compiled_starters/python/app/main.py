import base64  # noqa: F401
import sys


# TODO: Uncomment the code below to pass the first stage
# def load_ranks(name):
#     """Reads <name>.tiktoken: one `<base64 token> <rank>` pair per line."""
#     ranks = {}
#     with open(f"{name}.tiktoken", "rb") as f:
#         for line in f:
#             if not line.strip():
#                 continue
#             token, rank = line.split()
#             ranks[base64.b64decode(token)] = int(rank)
#     return ranks
#
#
# def print_ids(ids):
#     print(" ".join(str(i) for i in ids))


def main():
    # You can use print statements as follows for debugging, they'll be visible when running tests.
    print("Logs from your program will appear here!", file=sys.stderr)

    # TODO: Uncomment the code below to pass the first stage
    # name, command, *args = sys.argv[1:]
    # ranks = load_ranks(name)
    #
    # if command == "n_vocab":
    #     print_ids([max(ranks.values()) + 1])
    # else:
    #     print(f"Unknown command: {command}", file=sys.stderr)
    #     sys.exit(1)


if __name__ == "__main__":
    main()
