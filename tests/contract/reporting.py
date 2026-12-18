import os
import sys


def record_request(message: str) -> None:
    if os.getenv("INTEGRATION_DEBUG") == "1":
        print(f"\n  HTTP {message}", file=sys.stderr)
