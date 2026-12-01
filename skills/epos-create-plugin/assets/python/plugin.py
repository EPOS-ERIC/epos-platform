import sys


def convert(data: bytes) -> bytes:
    """Identity example; replace with the requested conversion."""
    if not data:
        raise ValueError("input is empty")
    return data


def main() -> int:
    try:
        output = convert(sys.stdin.buffer.read())
        sys.stdout.buffer.write(output)
        sys.stdout.buffer.flush()
    except (OSError, ValueError) as error:
        print(error, file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
