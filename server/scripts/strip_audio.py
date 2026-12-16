#!/usr/bin/env python3
"""Prepare sign reference videos: remove the audio track and rename each file
to just its sign number (e.g. 28_dobrze_20261118_133857.mp4 -> 28.mp4).

The number is the line number from slowa.txt, which maps it to a gloss, so the
file name itself does not carry the gloss.

The video stream is copied without re-encoding (ffmpeg -c:v copy), so the
image quality does not change and it takes well under a second per file.
Files that already have no audio are not converted again, and files that are
already named <number>.mp4 are left as they are, so the script can be re-run.

Requires ffmpeg and ffprobe in PATH.

Usage:
    python3 strip_audio.py <directory> [--dry-run]
"""

import argparse
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

# Leading sign number, followed by "_<anything>" or nothing: "28_dobrze_....mp4", "28.mp4"
NUMBER_RE = re.compile(r"^(\d+)(?:_.*)?$")


def has_audio(path: Path) -> bool:
    result = subprocess.run(
        ["ffprobe", "-v", "error", "-select_streams", "a",
         "-show_entries", "stream=index", "-of", "csv=p=0", str(path)],
        capture_output=True, text=True, check=True,
    )
    return result.stdout.strip() != ""


def strip_audio(path: Path) -> None:
    # Write to a temp file next to the original and swap only on success,
    # so a failed conversion never leaves a broken video behind.
    tmp = path.with_name(f".{path.stem}.noaudio.tmp.mp4")
    try:
        subprocess.run(
            ["ffmpeg", "-v", "error", "-y", "-i", str(path),
             "-map", "0:v", "-c:v", "copy", "-an",
             "-movflags", "+faststart",  # metadata at the start: playback can begin while streaming
             str(tmp)],
            check=True,
        )
        tmp.replace(path)
    finally:
        tmp.unlink(missing_ok=True)


def plan_renames(videos: list[Path]) -> tuple[dict[Path, Path], list[str]]:
    """Map each video to <number>.mp4. Returns (renames, problems); files with a
    problem (no number, or several files with the same number) are not renamed."""
    by_number: dict[int, list[Path]] = defaultdict(list)
    problems = []
    for video in videos:
        match = NUMBER_RE.match(video.stem)
        if not match:
            problems.append(f"no sign number in name, not renamed: {video.name}")
            continue
        by_number[int(match.group(1))].append(video)

    renames = {}
    for number, files in sorted(by_number.items()):
        target = files[0].with_name(f"{number}.mp4")
        if len(files) > 1:
            names = ", ".join(f.name for f in files)
            problems.append(f"several files for sign {number}, none renamed: {names}")
        elif files[0] != target:
            renames[files[0]] = target
    return renames, problems


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("directory", type=Path, help="directory with .mp4 files")
    parser.add_argument("--dry-run", action="store_true", help="only show what would be done")
    args = parser.parse_args()

    if not args.directory.is_dir():
        print(f"error: {args.directory} is not a directory", file=sys.stderr)
        return 1

    videos = sorted(p for p in args.directory.iterdir() if p.suffix.lower() == ".mp4" and not p.name.startswith("."))
    if not videos:
        print(f"no .mp4 files in {args.directory}")
        return 0

    stripped = failed = 0
    for video in videos:
        try:
            if not has_audio(video):
                continue
            if not args.dry_run:
                strip_audio(video)
            print(f"{'has audio' if args.dry_run else 'stripped'}: {video.name}")
            stripped += 1
        except subprocess.CalledProcessError as e:
            failed += 1
            print(f"FAILED: {video.name} ({e})", file=sys.stderr)

    renames, problems = plan_renames(videos)
    for src, dst in renames.items():
        if not args.dry_run:
            src.rename(dst)
        print(f"{'would rename' if args.dry_run else 'renamed'}: {src.name} -> {dst.name}")
    for problem in problems:
        print(f"WARNING: {problem}", file=sys.stderr)

    verb = "would be" if args.dry_run else "were"
    print(f"\n{stripped} {verb} stripped of audio, {len(renames)} {verb} renamed, "
          f"{failed} failed, {len(problems)} warnings")
    return 1 if failed or problems else 0


if __name__ == "__main__":
    sys.exit(main())
