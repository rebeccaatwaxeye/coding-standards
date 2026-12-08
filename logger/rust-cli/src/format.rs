//! Formatters shared by the sinks (§14.5). Byte-for-byte identical to
//! `@nocturna/logger`'s formats — the parity fixtures in the tests of every
//! language's package assert this.

use crate::types::{LogEntry, LogError};

// ---- Level presentation ----

pub fn level_icon(level: &str) -> &'static str {
    match level {
        "DEBUG" => "\u{1f41b}",       // 🐛
        "INFO" => "\u{2139}\u{fe0f}", // ℹ️
        "WARN" => "\u{26a0}\u{fe0f}", // ⚠️
        "ERROR" => "\u{274c}",        // ❌
        "CRITICAL" => "\u{1f525}",    // 🔥
        _ => "",
    }
}

pub fn level_ansi(level: &str) -> &'static str {
    match level {
        "DEBUG" => "\x1b[36m",    // cyan
        "INFO" => "\x1b[32m",     // green
        "WARN" => "\x1b[33m",     // yellow
        "ERROR" => "\x1b[31m",    // red
        "CRITICAL" => "\x1b[35m", // magenta
        _ => "",
    }
}

const RESET: &str = "\x1b[0m";
const DIM: &str = "\x1b[2m";
const BOLD: &str = "\x1b[1m";
const LEVEL_PAD: usize = 8; // widest is "CRITICAL" = 8 chars

fn location_prefix(entry: &LogEntry) -> String {
    match &entry.location {
        Some(loc) => format!("/{}", loc),
        None => String::new(),
    }
}

/// ` {traceId=x, op=y, error=z}` suffix — the fixed order mirrors TS.
fn build_meta_suffix(entry: &LogEntry) -> String {
    let mut parts: Vec<String> = Vec::new();
    if let Some(trace_id) = &entry.trace_id {
        parts.push(format!("traceId={trace_id}"));
    }
    if let Some(op) = &entry.operation {
        parts.push(format!("op={op}"));
    }
    if let Some(error) = &entry.error {
        parts.push(format!("error={}", error.message));
    }
    if parts.is_empty() {
        String::new()
    } else {
        format!(" {{{}}}", parts.join(", "))
    }
}

/// Plain-text format for file sinks.
/// Format: `[2026-08-29 14:05:32] [ERROR  ] [module/file:line] message {meta}`
pub fn format_plain_text(entry: &LogEntry) -> String {
    let level = entry.level.padded();
    let tag = format!("{}{}", entry.module, location_prefix(entry));
    let meta = build_meta_suffix(entry);
    format!(
        "[{}] [{}] [{}] {}{}\n",
        entry.timestamp, level, tag, entry.message, meta
    )
}

/// One-liner JSON format for structured output (containers, log aggregators).
/// Each line is a complete JSON object — safe for log streaming.
/// Key order is fixed: ts, level, module, msg, loc, traceId, op, data, error.
pub fn format_json(entry: &LogEntry) -> String {
    let mut obj = serde_json::Map::new();
    obj.insert("ts".into(), serde_json::json!(entry.timestamp));
    obj.insert("level".into(), serde_json::json!(entry.level.as_str()));
    obj.insert("module".into(), serde_json::json!(entry.module));
    obj.insert("msg".into(), serde_json::json!(entry.message));
    if let Some(loc) = &entry.location {
        obj.insert("loc".into(), serde_json::json!(loc));
    }
    if let Some(trace_id) = &entry.trace_id {
        obj.insert("traceId".into(), serde_json::json!(trace_id));
    }
    if let Some(op) = &entry.operation {
        obj.insert("op".into(), serde_json::json!(op));
    }
    if let Some(data) = &entry.data {
        obj.insert("data".into(), data.clone());
    }
    if let Some(error) = &entry.error {
        obj.insert("error".into(), error_json(error));
    }
    format!("{}\n", serde_json::Value::Object(obj))
}

fn error_json(error: &LogError) -> serde_json::Value {
    let mut obj = serde_json::Map::new();
    obj.insert("name".into(), serde_json::json!(error.name));
    obj.insert("message".into(), serde_json::json!(error.message));
    if let Some(stack) = &error.stack {
        obj.insert("stack".into(), serde_json::json!(stack));
    }
    if let Some(code) = &error.code {
        obj.insert("code".into(), serde_json::json!(code));
    }
    serde_json::Value::Object(obj)
}

/// ANSI-formatted console line (terminal).
/// `[01-02-2026 14:05:32] 🔥 CRITICAL [module/file:12] message`
pub fn format_ansi(entry: &LogEntry) -> String {
    let icon = level_icon(entry.level.as_str());
    let ansi_level = level_ansi(entry.level.as_str());
    let location = location_prefix(entry);
    let meta = build_meta_suffix(entry);
    format!(
        "{DIM}[{ts}]{RESET} {ansi}{BOLD}{icon} {level:<width$}{RESET} {BOLD}{module}{location}{RESET} {message}{meta}\n",
        ts = entry.timestamp,
        ansi = ansi_level,
        icon = icon,
        level = entry.level.as_str(),
        width = LEVEL_PAD,
        module = entry.module,
        message = entry.message,
    )
}

#[cfg(test)]
#[allow(clippy::unwrap_used, clippy::expect_used)]
mod tests {
    use super::*;
    use crate::types::LogLevel;

    // Parity fixtures — logger/parity-fixtures.json is the canonical source,
    // shared by every language's format suite (§14.9). Assertions against it
    // are byte-for-byte. Read at test runtime (not include_str!) so
    // `cargo package` never needs a file outside the crate root.

    fn fixtures() -> serde_json::Value {
        let path = concat!(env!("CARGO_MANIFEST_DIR"), "/../parity-fixtures.json");
        serde_json::from_str(&std::fs::read_to_string(path).unwrap()).unwrap()
    }

    fn fixture_entry(fx: &serde_json::Value, case: &serde_json::Value) -> LogEntry {
        let base = &fx["base"];
        let mut entry = LogEntry {
            timestamp: base["timestamp"].as_str().unwrap().into(),
            level: LogLevel::parse(case["level"].as_str().unwrap()).unwrap(),
            module: base["module"].as_str().unwrap().into(),
            message: base["message"].as_str().unwrap().into(),
            location: None,
            trace_id: None,
            operation: None,
            data: None,
            error: None,
        };
        if let Some(v) = case.get("location").and_then(|v| v.as_str()) {
            entry.location = Some(v.into());
        }
        if let Some(v) = case.get("traceId").and_then(|v| v.as_str()) {
            entry.trace_id = Some(v.into());
        }
        if let Some(v) = case.get("operation").and_then(|v| v.as_str()) {
            entry.operation = Some(v.into());
        }
        if let Some(v) = case.get("data") {
            entry.data = Some(v.clone());
        }
        if let Some(v) = case.get("error") {
            entry.error = Some(LogError {
                name: v["name"].as_str().unwrap().into(),
                message: v["message"].as_str().unwrap().into(),
                stack: None,
                code: None,
            });
        }
        entry
    }

    fn base_entry(fx: &serde_json::Value, level: LogLevel) -> LogEntry {
        let base = &fx["base"];
        LogEntry {
            timestamp: base["timestamp"].as_str().unwrap().into(),
            level,
            module: base["module"].as_str().unwrap().into(),
            message: base["message"].as_str().unwrap().into(),
            location: None,
            trace_id: None,
            operation: None,
            data: None,
            error: None,
        }
    }

    #[test]
    fn plain_text_parity_fixtures() {
        let fx = fixtures();
        for case in fx["plain_text"].as_array().unwrap() {
            assert_eq!(
                format_plain_text(&fixture_entry(&fx, case)),
                case["expected"].as_str().unwrap(),
                "{}",
                case["name"]
            );
        }
    }

    #[test]
    fn json_parity_fixtures() {
        let fx = fixtures();
        for case in fx["json"].as_array().unwrap() {
            assert_eq!(
                format_json(&fixture_entry(&fx, case)),
                case["expected"].as_str().unwrap(),
                "{}",
                case["name"]
            );
        }
    }

    #[test]
    fn ansi_parity_fixtures() {
        let fx = fixtures();
        let ansi = &fx["ansi"];

        let line = format_ansi(&base_entry(&fx, LogLevel::Info));
        assert!(line.contains(ansi["dim_timestamp"].as_str().unwrap()));

        for case in ansi["levels"].as_array().unwrap() {
            let level = LogLevel::parse(case["level"].as_str().unwrap()).unwrap();
            let line = format_ansi(&base_entry(&fx, level));
            assert!(
                line.contains(case["ansi"].as_str().unwrap()),
                "missing colour for {}",
                case["level"]
            );
            assert!(
                line.contains(case["icon"].as_str().unwrap()),
                "missing icon for {}",
                case["level"]
            );
        }

        let bold = &ansi["bold_module_with_location"];
        let mut entry = base_entry(&fx, LogLevel::Info);
        entry.location = Some(bold["location"].as_str().unwrap().into());
        assert!(format_ansi(&entry).contains(bold["expected"].as_str().unwrap()));
    }

    // ---- language-specific extras (not part of the shared fixtures) ----

    #[test]
    fn json_omits_optional_fields_when_absent() {
        let fx = fixtures();
        let line = format_json(&base_entry(&fx, LogLevel::Info));
        assert!(line.ends_with('\n'));
        let value: serde_json::Value = serde_json::from_str(line.trim_end()).unwrap();
        assert!(value.get("loc").is_none());
        assert!(value.get("traceId").is_none());
        assert!(value.get("op").is_none());
        assert!(value.get("data").is_none());
        assert!(value.get("error").is_none());
    }
}
