import { appendFileSync, existsSync, mkdirSync } from 'node:fs'
import { join } from 'node:path'
import { formatJson } from '../format.js'
import type { LogEntry, Sink } from '../types.js'

/**
 * Options for the structured JSON sink.
 */
export interface JsonSinkOptions {
	/** Output destination. Default: `stdout`. */
	output?: 'stdout' | 'file'
	/** File path when output is `file`. Default: `./logs/structured.jsonl` */
	filePath?: string
	/** Write stream for `stdout` mode. Default: `process.stdout` (injectable for tests). */
	stream?: NodeJS.WriteStream
}

/**
 * Structured JSON sink — one JSON object per line (JSONL).
 *
 * Use in containerised services where the platform collects logs
 * (Uptrace, Loki, Bugsink, CloudWatch, etc.).
 *
 * When `LOG_FORMAT=json` is set on a Node server (no browser `window`), the
 * createLogger factory wires this in as the default sink.
 */
export function jsonSink(options: JsonSinkOptions = {}): Sink {
	const output = options.output ?? 'stdout'
	const streamOption = options.stream

	if (output === 'stdout') {
		const stream = streamOption ?? process.stdout
		return {
			write(entry: LogEntry) {
				stream.write(formatJson(entry))
			}
		}
	}

	// File mode
	const filePath = options.filePath ?? join('./logs', 'structured.jsonl')

	try {
		ensureDir(dirname(filePath))
	} catch {
		// best effort — write will fail and be caught there
	}

	return {
		write(entry: LogEntry) {
			try {
				appendFileSync(filePath, formatJson(entry))
			} catch (err) {
				const message = err instanceof Error ? err.message : String(err)
				process.stderr.write(`[logger/json] write failed: ${message}\n`)
			}
		}
	}
}

function ensureDir(dir: string): void {
	if (existsSync(dir)) {
		return
	}
	try {
		mkdirSync(dir)
	} catch (err) {
		// Recursive mkdirSync hangs on musl when an ancestor is not
		// writable (e.g. EPERM under procfs) — create one level at a
		// time so unwritable ancestors throw instead of blocking.
		if ((err as NodeJS.ErrnoException).code === 'ENOENT' && dir !== dirname(dir)) {
			ensureDir(dirname(dir))
			mkdirSync(dir)
		} else {
			throw err
		}
	}
}

function dirname(p: string): string {
	const lastSlash = Math.max(p.lastIndexOf('/'), p.lastIndexOf('\\'))
	return lastSlash <= 0 ? '.' : p.slice(0, lastSlash)
}
