"""Global handler tests — the exit path is monkeypatched out."""

import dataclasses
import os
import sys
import threading
import time
from types import SimpleNamespace

import pytest

import nocturna_logger.global_handlers as handlers_module
from nocturna_logger import install_global_handlers
from nocturna_logger.types import LogMeta


class _ExitSentinel(BaseException):
    def __init__(self, code):
        super().__init__(f"exit {code}")
        self.code = code


@pytest.fixture(autouse=True)
def fresh_hooks(monkeypatch):
    monkeypatch.setattr(handlers_module, "_INSTALLED", False)
    monkeypatch.setattr(sys, "excepthook", sys.excepthook)
    monkeypatch.setattr(threading, "excepthook", threading.excepthook)


class CaptureLogger:
    def __init__(self):
        self.entries = []

    def critical(self, message, meta):
        self.entries.append((message, meta))

    def critical_with(self, message, meta):
        raise AssertionError("global handlers must call logger.critical, not critical_with")


@pytest.fixture
def fake_exit(monkeypatch):
    monkeypatch.setattr(time, "sleep", lambda _seconds: None)
    codes = []

    def _fake_exit(code):
        codes.append(code)
        raise _ExitSentinel(code)

    monkeypatch.setattr(os, "_exit", _fake_exit)
    return codes


def test_install_registers_excepthooks():
    logger = CaptureLogger()
    install_global_handlers(logger)
    assert sys.excepthook is not None
    assert threading.excepthook is not None


def test_excepthook_logs_critical_with_details(monkeypatch):
    logger = CaptureLogger()
    install_global_handlers(logger)
    captured = {}
    monkeypatch.setattr(
        handlers_module,
        "_log_critical_and_exit",
        lambda log, error, error_type: captured.update(
            {"log": log, "error": error, "type": error_type}
        ),
    )

    try:
        raise ValueError("boom")
    except ValueError as exc:
        sys.excepthook(type(exc), exc, exc.__traceback__)

    assert captured["type"] == "uncaughtException"
    error = dataclasses.asdict(captured["error"])
    assert error["name"] == "ValueError"
    assert error["message"] == "boom"
    assert "boom" in error["stack"]


def test_thread_excepthook_logs_critical(monkeypatch):
    logger = CaptureLogger()
    install_global_handlers(logger)
    captured = {}
    monkeypatch.setattr(
        handlers_module,
        "_log_critical_and_exit",
        lambda log, error, error_type: captured.update(
            {"log": log, "error": error, "type": error_type}
        ),
    )

    try:
        raise OSError("thread died")
    except OSError as exc:
        threading.excepthook(
            threading.ExceptHookArgs((type(exc), exc, exc.__traceback__, None))
        )

    assert captured["type"] == "unhandledThreadException"
    error = dataclasses.asdict(captured["error"])
    assert error["name"] == "OSError"
    assert error["message"] == "thread died"


def test_thread_excepthook_ignores_system_exit(monkeypatch):
    called = {}
    monkeypatch.setattr(
        handlers_module,
        "_log_critical_and_exit",
        lambda log, error, error_type: called.update({"called": True}),
    )
    logger = CaptureLogger()
    install_global_handlers(logger)
    threading.excepthook(
        threading.ExceptHookArgs((SystemExit, SystemExit(), None, None))
    )
    assert called == {}


def test_install_is_idempotent(monkeypatch):
    logger = CaptureLogger()
    install_global_handlers(logger)
    first_hook = sys.excepthook
    install_global_handlers(logger)
    assert sys.excepthook is first_hook


def test_excepthook_calls_critical_and_exits_one(monkeypatch, fake_exit):
    logger = CaptureLogger()
    install_global_handlers(logger)

    with pytest.raises(_ExitSentinel) as exc_info:
        sys.excepthook(ValueError, ValueError("boom"), None)

    assert exc_info.value.code == 1
    assert fake_exit == [1]
    assert len(logger.entries) == 1
    message, meta = logger.entries[0]
    assert isinstance(message, str) and message
    assert isinstance(meta, LogMeta)
    assert meta.data == {"type": "uncaughtException"}
    assert meta.error is not None
    assert meta.error.name == "ValueError"
    assert meta.error.message == "boom"


def test_thread_excepthook_non_system_exit_calls_critical_and_exits(monkeypatch, fake_exit):
    logger = CaptureLogger()
    install_global_handlers(logger)

    args = SimpleNamespace(exc_type=OSError, exc_value=OSError("thread boom"), exc_traceback=None)
    with pytest.raises(_ExitSentinel) as exc_info:
        threading.excepthook(args)

    assert exc_info.value.code == 1
    assert fake_exit == [1]
    assert len(logger.entries) == 1
    _, meta = logger.entries[0]
    assert meta.data == {"type": "unhandledThreadException"}
    assert meta.error.name == "OSError"
    assert meta.error.message == "thread boom"


def test_thread_excepthook_system_exit_does_not_log_or_exit(monkeypatch):
    logger = CaptureLogger()
    exits = []
    monkeypatch.setattr(os, "_exit", exits.append)
    install_global_handlers(logger)

    args = SimpleNamespace(exc_type=SystemExit, exc_value=SystemExit(), exc_traceback=None)
    threading.excepthook(args)

    assert logger.entries == []
    assert exits == []


def test_force_reinstall_binds_new_logger(monkeypatch, fake_exit):
    first = CaptureLogger()
    second = CaptureLogger()
    install_global_handlers(first)
    first_hook = sys.excepthook

    install_global_handlers(second)
    assert sys.excepthook is first_hook

    install_global_handlers(second, force=True)
    assert sys.excepthook is not first_hook

    with pytest.raises(_ExitSentinel):
        sys.excepthook(RuntimeError, RuntimeError("new owner"), None)

    assert first.entries == []
    assert len(second.entries) == 1
