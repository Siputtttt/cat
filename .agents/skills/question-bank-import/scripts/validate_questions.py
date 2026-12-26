#!/usr/bin/env python3
"""Validate CPNS CAT question bank JSON files against the tes-casn schema."""

import json
import sys
from collections import Counter
from pathlib import Path

VALID_CATEGORIES = {"TWK", "TIU", "TKP"}
VALID_DIFFICULTIES = {"easy", "medium", "hard"}
EXPECTED_KEYS = {"A", "B", "C", "D", "E"}
VALID_IMAGE_PREFIXES = ("/", "https://", "http://")


def is_non_empty_str(value) -> bool:
    return isinstance(value, str) and bool(value.strip())


def validate_question(item, label: str, seen_ids: dict) -> list[str]:
    errors = []
    if not isinstance(item, dict):
        return [f"{label}: expected object, got {type(item).__name__}"]

    qid = item.get("id")
    if not is_non_empty_str(qid):
        errors.append(f"{label}: 'id' must be a non-empty string")
    else:
        if qid in seen_ids:
            errors.append(f"{label}: duplicate id '{qid}' (already seen in {seen_ids[qid]})")
        else:
            seen_ids[qid] = label
        label = f"{label} ({qid})"

    category = item.get("category")
    if category not in VALID_CATEGORIES:
        errors.append(f"{label}: 'category' must be one of {sorted(VALID_CATEGORIES)}, got {category!r}")

    if not is_non_empty_str(item.get("topic")):
        errors.append(f"{label}: 'topic' must be a non-empty string")

    difficulty = item.get("difficulty")
    if difficulty is not None and difficulty not in VALID_DIFFICULTIES:
        errors.append(f"{label}: 'difficulty' must be one of {sorted(VALID_DIFFICULTIES)}, got {difficulty!r}")

    if not is_non_empty_str(item.get("prompt")):
        errors.append(f"{label}: 'prompt' must be a non-empty string")

    image_url = item.get("image_url")
    if image_url is not None:
        if not isinstance(image_url, str) or not image_url.startswith(VALID_IMAGE_PREFIXES):
            errors.append(f"{label}: 'image_url' must be null or start with /, http://, or https://")

    if not is_non_empty_str(item.get("explanation")):
        errors.append(f"{label}: 'explanation' must be a non-empty string")

    options = item.get("options")
    if not isinstance(options, list) or len(options) != 5:
        errors.append(f"{label}: 'options' must be a list of exactly 5 items")
        return errors

    keys = []
    scores = []
    for idx, opt in enumerate(options):
        if not isinstance(opt, dict):
            errors.append(f"{label}: options[{idx}] must be an object")
            continue
        key = opt.get("key")
        keys.append(key)
        if not is_non_empty_str(opt.get("text")):
            errors.append(f"{label}: options[{idx}].text must be a non-empty string")
        score = opt.get("score")
        if isinstance(score, bool) or not isinstance(score, int):
            errors.append(f"{label}: options[{idx}].score must be an integer, got {score!r}")
        else:
            scores.append(score)

    if set(keys) != EXPECTED_KEYS or len(keys) != 5:
        errors.append(f"{label}: option keys must be exactly A-E without duplicates, got {keys}")

    if len(scores) == 5 and category in VALID_CATEGORIES:
        sorted_scores = sorted(scores)
        if category in {"TWK", "TIU"} and sorted_scores != [0, 0, 0, 0, 5]:
            errors.append(f"{label}: {category} scores must be [0, 0, 0, 0, 5], got {sorted_scores}")
        elif category == "TKP" and sorted_scores != [1, 2, 3, 4, 5]:
            errors.append(f"{label}: TKP scores must be [1, 2, 3, 4, 5], got {sorted_scores}")

    return errors


def load_questions(path: Path) -> list:
    data = json.loads(path.read_text(encoding="utf-8"))
    if isinstance(data, list):
        return data
    if isinstance(data, dict) and isinstance(data.get("questions"), list):
        return data["questions"]
    if isinstance(data, dict):
        return [data]
    raise ValueError("JSON root must be a question array, object with 'questions' array, or single question object")


def main(argv: list[str]) -> int:
    if not argv:
        print("Usage: validate_questions.py <file1.json> [file2.json ...]", file=sys.stderr)
        return 2

    all_errors: list[str] = []
    seen_ids: dict[str, str] = {}
    category_counts: Counter = Counter()
    total = 0

    for raw_path in argv:
        path = Path(raw_path)
        if not path.is_file():
            all_errors.append(f"{raw_path}: file not found")
            continue
        try:
            questions = load_questions(path)
        except Exception as exc:
            all_errors.append(f"{raw_path}: failed to load JSON ({exc})")
            continue

        for idx, item in enumerate(questions):
            total += 1
            errs = validate_question(item, f"{raw_path}[{idx}]", seen_ids)
            all_errors.extend(errs)
            if not errs and isinstance(item, dict):
                category_counts[item["category"]] += 1

    if all_errors:
        print(f"INVALID ({len(all_errors)} error(s)):", file=sys.stderr)
        for err in all_errors:
            print(f"  - {err}", file=sys.stderr)
        return 1

    summary = ", ".join(f"{cat}: {category_counts[cat]}" for cat in sorted(VALID_CATEGORIES))
    print(f"VALID: {total} question(s) checked ({summary})")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
