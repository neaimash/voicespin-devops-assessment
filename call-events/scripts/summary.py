import json
import sys


def summarize(filename):
    valid = 0
    invalid = 0
    counts = {}

    try:
        with open(filename, "r", encoding="utf-8") as file:
            for line in file:
                try:
                    event = json.loads(line)
                except json.JSONDecodeError:
                    invalid += 1
                    continue

                if not isinstance(event, dict):
                    invalid += 1
                    continue

                session_id = event.get("session_id")
                event_type = event.get("event_type")

                if (
                    not isinstance(session_id, str)
                    or not session_id.strip()
                    or not isinstance(event_type, str)
                    or not event_type.strip()
                ):
                    invalid += 1
                    continue

                event_type = event_type.strip()

                valid += 1
                counts[event_type] = counts.get(event_type, 0) + 1

    except (OSError, UnicodeError) as error:
        print(f"Error reading file: {error}", file=sys.stderr)
        return 1

    print(f"Valid events: {valid}")
    print(f"Invalid lines: {invalid}")
    print("Events by type:")

    for event_type, count in sorted(counts.items()):
        print(f"  {event_type}: {count}")

    return 0


if __name__ == "__main__":
    if len(sys.argv) != 2:
        print("Usage: python summary.py <events.jsonl>", file=sys.stderr)
        sys.exit(1)

    sys.exit(summarize(sys.argv[1]))