"""Read release metadata and gate an exact-version legacy updater test."""

import argparse
import json
import os
import re
import sys
from pathlib import Path


BASELINE = "0.0.1"
VERSION = re.compile(r"[0-9]+\.[0-9]+\.[0-9]+")
SAFE_TAG = re.compile(r"[A-Za-z0-9._-]{1,100}")


def release_tag(item):
    if not isinstance(item, dict) or not isinstance(item.get("draft"), bool):
        raise ValueError("invalid release metadata")
    if item["draft"]:
        return None
    tag = item.get("tag_name")
    published = item.get("published_at")
    if (
        not isinstance(tag, str)
        or not SAFE_TAG.fullmatch(tag)
        or not isinstance(published, str)
        or not published
    ):
        raise ValueError("invalid published release metadata")
    return tag


def status_label(status):
    return status if re.fullmatch(r"[1-5][0-9]{2}", status) else "unknown"


def resolve(expected, releases_status, releases, baseline_status, baseline):
    """Return (eligible, detail); malformed or inaccessible metadata fails."""
    if not VERSION.fullmatch(expected) or len(expected) > 100:
        raise ValueError("expected_version must be a plain X.Y.Z version")
    if releases_status != "200":
        raise ValueError(f"release list request failed (HTTP {status_label(releases_status)})")
    if baseline_status not in ("200", "404"):
        raise ValueError(f"baseline release request failed (HTTP {status_label(baseline_status)})")
    if not isinstance(releases, list):
        raise ValueError("invalid release list metadata")
    latest = next((tag for item in releases if (tag := release_tag(item))), None)
    baseline_tag = release_tag(baseline) if baseline_status == "200" else None
    if baseline_tag is not None and baseline_tag != BASELINE:
        raise ValueError("unexpected baseline release tag")

    if expected != latest:
        return False, f"expected {expected}; newest public release in response: {latest or 'none'}"
    if baseline_tag is None:
        return False, f"baseline {BASELINE} is not published"
    if expected == BASELINE:
        return False, f"expected {expected} is already the baseline"
    return True, f"expected published version {expected}; baseline {BASELINE}"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expected", required=True)
    parser.add_argument("--releases-status", required=True)
    parser.add_argument("--releases-file", required=True, type=Path)
    parser.add_argument("--baseline-status", required=True)
    parser.add_argument("--baseline-file", required=True, type=Path)
    parser.add_argument("--mode", choices=("push", "workflow_dispatch"), required=True)
    args = parser.parse_args()

    # Do not parse or print error response bodies.
    try:
        releases = (
            json.loads(args.releases_file.read_text())
            if args.releases_status == "200"
            else None
        )
        baseline = (
            json.loads(args.baseline_file.read_text())
            if args.baseline_status == "200"
            else None
        )
        eligible, detail = resolve(
            args.expected, args.releases_status, releases, args.baseline_status, baseline
        )
    except (OSError, json.JSONDecodeError, UnicodeError):
        detail = "could not read valid release metadata"
        eligible = None
    except ValueError as error:
        # Raised only by the fixed validation messages above.
        detail = str(error)
        eligible = None

    # print only validated target/tag values and fixed messages
    status = "READY" if eligible else "HOLD" if eligible is False else "FAIL"
    message = f"{status}: {detail}"
    print(message, file=sys.stderr if eligible is None else sys.stdout)
    with open(os.environ["GITHUB_STEP_SUMMARY"], "a") as summary:
        summary.write(f"## Legacy updater verification gate\n\n{message}\n")
        if eligible is not True:
            summary.write("\nNo upgrade was verified; platform matrix did not run.\n")

    if eligible is None or (eligible is False and args.mode == "workflow_dispatch"):
        return 1
    with open(os.environ["GITHUB_OUTPUT"], "a") as output:
        output.write(f"eligible={str(eligible).lower()}\nexpected={args.expected}\n")
    return 0


if __name__ == "__main__":
    sys.exit(main())
