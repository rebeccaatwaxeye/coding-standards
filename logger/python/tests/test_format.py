"""Format parity tests — ../../parity-fixtures.json is the canonical source,
shared by every language's format suite (§14.9). Assertions against it are
byte-for-byte; language-specific extras live at the bottom.
"""

import json
import os
from pathlib import Path

from nocturna_logger.format import format_ansi, format_json, format_plain_text
from nocturna_logger.types import make_entry as _make_entry

FIXTURES = json.loads(
    (Path(__file__).resolve().parents[2] / "parity-fixtures.json").read_text(
        encoding="utf-8"
    )
)


def fixture_entry(case):
    entry = _make_entry(
        timestamp=FIXTURES["base"]["timestamp"],
        level=case["level"],
        module=FIXTURES["base"]["module"],
        message=FIXTURES["base"]["message"],
    )
    for key in ("location", "traceId", "operation", "data", "error"):
        if key in case:
            entry[key] = case[key]
    return entry


def base_entry(level="INFO", **overrides):
    entry = _make_entry(
        timestamp=FIXTURES["base"]["timestamp"],
        level=level,
        module=FIXTURES["base"]["module"],
        message=FIXTURES["base"]["message"],
    )
    entry.update(overrides)
    return entry


# ---- plain text — parity fixtures ----


def test_plain_text_parity_fixtures():
    for case in FIXTURES["plain_text"]:
        assert format_plain_text(fixture_entry(case)) == case["expected"], case["name"]


# ---- json — parity fixtures ----


def test_json_parity_fixtures():
    for case in FIXTURES["json"]:
        assert format_json(fixture_entry(case)) == case["expected"], case["name"]


# ---- ansi — parity fixtures ----


def test_ansi_wraps_timestamp_in_dim_codes():
    assert FIXTURES["ansi"]["dim_timestamp"] in format_ansi(base_entry())


def test_ansi_maps_each_level_to_colour_and_icon():
    for case in FIXTURES["ansi"]["levels"]:
        line = format_ansi(base_entry(case["level"]))
        assert case["ansi"] in line, f"missing colour for {case['level']}"
        assert case["icon"] in line, f"missing icon for {case['level']}"


def test_ansi_bolds_the_module_tag():
    bold = FIXTURES["ansi"]["bold_module_with_location"]
    line = format_ansi(base_entry(location=bold["location"]))
    assert bold["expected"] in line


# ---- language-specific extras (not part of the shared fixtures) ----


def test_json_omits_optional_fields_when_absent():
    value = json.loads(format_json(base_entry()))
    assert "loc" not in value
    assert "traceId" not in value
    assert "op" not in value
    assert "data" not in value
    assert "error" not in value


def test_ansi_meta_suffix_matches_plain_text():
    entry = base_entry(traceId="t", error={"message": "m"})
    ansi_line = format_ansi(entry)
    plain_line = format_plain_text(entry)
    assert "{traceId=t, error=m}" in ansi_line
    assert "{traceId=t, error=m}" in plain_line


def test_browser_args_badge_style_and_colour():
    from nocturna_logger.format import format_browser_args

    args = format_browser_args(base_entry(location="ui.py:3"))
    badge, badge_style, reset_style = args[0], args[1], args[2]
    assert badge.startswith("%c api/ui.py:3 %c")
    assert "INFO" in badge
    assert badge_style.startswith("background:#") and "color:#fff" in badge_style
    assert reset_style == "background:transparent;color:inherit;"


def test_browser_args_colour_is_deterministic_per_module():
    from nocturna_logger.format import format_browser_args

    a = format_browser_args(base_entry(module="api"))[0]
    b = format_browser_args(base_entry(module="api"))[0]
    c = format_browser_args(base_entry(module="worker"))[0]
    assert a == b and a != c


def test_browser_args_appends_error():
    from nocturna_logger.format import format_browser_args

    error = {"name": "TypeError", "message": "x"}
    args = format_browser_args(base_entry(error=error))
    assert args[-1] == error


# ---- JSON default fallback for non-JSON-serialisable values ----


class _FakeScalar:
    def __init__(self, value):
        self._value = value

    def item(self):
        return self._value


class _BrokenScalar:
    def item(self):
        raise RuntimeError("item failed")


class _CustomPathLike:
    def __fspath__(self):
        return "/from/fspath"


def test_format_json_stringifies_non_json_values():
    from pathlib import PurePosixPath

    entry = base_entry(
        data={
            "path": Path("/tmp/x"),
            "pure": PurePosixPath("/pure/y"),
            "fspath": _CustomPathLike(),
            "scalar": _FakeScalar(3.5),
            "str_scalar": _FakeScalar("ok"),
            "none_scalar": _FakeScalar(None),
            "list_scalar": _FakeScalar([1, 2]),
            "broken": _BrokenScalar(),
            "custom": object(),
        }
    )
    parsed = json.loads(format_json(entry))
    data = parsed["data"]
    assert data["path"] == "/tmp/x"
    assert data["pure"] == "/pure/y"
    assert data["fspath"] == "/from/fspath"
    assert data["scalar"] == 3.5
    assert data["str_scalar"] == "ok"
    assert data["none_scalar"] is None
    assert data["list_scalar"] == str([1, 2])
    assert isinstance(data["broken"], str) and "_BrokenScalar" in data["broken"]
    assert isinstance(data["custom"], str) and data["custom"]


def test_format_json_handles_broken_item_property_and_fspath():
    class BrokenItemProp:
        @property
        def item(self):
            raise RuntimeError("property access failed")

        def __str__(self):
            return "broken-item-prop"

    class BrokenFspath(os.PathLike):
        def __fspath__(self):
            raise RuntimeError("fspath failed")

        def __str__(self):
            return "broken-fspath"

    class BrokenEverything:
        @property
        def item(self):
            raise RuntimeError("property failed")

        def __str__(self):
            raise ValueError("str failed")

    entry = base_entry(
        data={
            "item_prop": BrokenItemProp(),
            "fspath": BrokenFspath(),
            "both_broken": BrokenEverything(),
        }
    )
    parsed = json.loads(format_json(entry))
    assert parsed["data"]["item_prop"] == "broken-item-prop"
    assert parsed["data"]["fspath"] == "broken-fspath"
    assert parsed["data"]["both_broken"] == "<unprintable BrokenEverything>"


def test_json_sink_stays_enabled_with_broken_item_property_and_fspath(capsys):
    from nocturna_logger import LogMeta, create_logger
    from nocturna_logger.sinks import JsonSink

    class BrokenItemProp:
        @property
        def item(self):
            raise RuntimeError("property access failed")

    class BrokenFspath(os.PathLike):
        def __fspath__(self):
            raise RuntimeError("fspath failed")

    log = create_logger("json-guard", level="INFO", sinks=[JsonSink()])
    log.info("first", LogMeta(data={"a": BrokenItemProp(), "b": BrokenFspath()}))
    log.info("second", LogMeta(data={"ok": 1}))

    captured = capsys.readouterr()
    lines = captured.out.splitlines()
    assert len(lines) == 2
    assert "sink failed" not in captured.err
    assert json.loads(lines[1])["data"] == {"ok": 1}
