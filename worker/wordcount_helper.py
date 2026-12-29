"""Word-count helper invoked by the analysis pipeline.

Usage: python wordcount_helper.py <path-to-text-file>
Prints the number of whitespace-separated tokens in the file.
"""

import sys


def count_words(path):
    with open(path, encoding="utf-8") as handle:
        return len(handle.read().split())


def main(argv):
    if len(argv) != 2:
        print("usage: wordcount_helper.py <path-to-text-file>", file=sys.stderr)
        return 2
    print(count_words(argv[1]))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
