import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { formatAnsi, formatBrowserArgs, formatJson, formatPlainText } from './format.js'
import type { LogEntry } from './types.js'

// Parity fixtures — ../../parity-fixtures.json is the canonical source,
// shared by every language's format suite (§14.9). Assertions against it are
// byte-for-byte; language-specific extras live at the bottom.

interface ParityCase {
	name: string
	level: LogEntry['level']
	location?: string
	traceId?: string
	operation?: string
	data?: unknown
	error?: { name: string; message: string }
	expected: string
}

interface ParityFixtures {
	base: { timestamp: string; module: string; message: string }
	plain_text: ParityCase[]
	json: ParityCase[]
	ansi: {
		dim_timestamp: string
		levels: Array<{ level: LogEntry['level']; ansi: string; icon: string }>
		bold_module_with_location: { location: string; expected: string }
	}
}

const fixtures = JSON.parse(
	readFileSync(new URL('../../parity-fixtures.json', import.meta.url), 'utf8')
) as ParityFixtures

function fixtureEntry(c: ParityCase): LogEntry {
	return {
		timestamp: fixtures.base.timestamp,
		level: c.level,
		module: fixtures.base.module,
		message: fixtures.base.message,
		...(c.location !== undefined && { location: c.location }),
		...(c.traceId !== undefined && { traceId: c.traceId }),
		...(c.operation !== undefined && { operation: c.operation }),
		...(c.data !== undefined && { data: c.data }),
		...(c.error !== undefined && { error: c.error })
	}
}

function baseEntry(level: LogEntry['level'] = 'INFO'): LogEntry {
	return {
		timestamp: fixtures.base.timestamp,
		level,
		module: fixtures.base.module,
		message: fixtures.base.message
	}
}

describe('formatPlainText — parity fixtures', () => {
	for (const c of fixtures.plain_text) {
		it(c.name, () => {
			expect(formatPlainText(fixtureEntry(c))).toBe(c.expected)
		})
	}
})

describe('formatJson — parity fixtures', () => {
	for (const c of fixtures.json) {
		it(c.name, () => {
			expect(formatJson(fixtureEntry(c))).toBe(c.expected)
		})
	}
})

describe('formatAnsi — parity fixtures', () => {
	it('wraps the timestamp in dim codes', () => {
		expect(formatAnsi(baseEntry())).toContain(fixtures.ansi.dim_timestamp)
	})

	it('maps each level to its ANSI colour and icon', () => {
		for (const { level, ansi, icon } of fixtures.ansi.levels) {
			const line = formatAnsi(baseEntry(level))
			expect(line, `missing colour for ${level}`).toContain(ansi)
			expect(line, `missing icon for ${level}`).toContain(icon)
		}
	})

	it('bolds the module tag', () => {
		const bold = fixtures.ansi.bold_module_with_location
		const line = formatAnsi({ ...baseEntry(), location: bold.location })
		expect(line).toContain(bold.expected)
	})
})

// ---- Language-specific extras (not part of the shared fixtures) ----

function makeEntry(overrides: Partial<LogEntry> = {}): LogEntry {
	return { ...baseEntry(), ...overrides }
}

describe('formatJson — omissions', () => {
	it('omits optional fields when absent', () => {
		const parsed = JSON.parse(formatJson(makeEntry())) as Record<string, unknown>
		expect(parsed).not.toHaveProperty('loc')
		expect(parsed).not.toHaveProperty('traceId')
		expect(parsed).not.toHaveProperty('op')
		expect(parsed).not.toHaveProperty('data')
		expect(parsed).not.toHaveProperty('error')
	})
})

describe('formatBrowserArgs', () => {
	it('returns a badge with style, reset style, and message parts', () => {
		const args = formatBrowserArgs(makeEntry({ location: 'ui.ts:3' }))
		const [badge, badgeStyle, resetStyle] = args
		expect(args.length).toBeGreaterThanOrEqual(3)
		expect(badge).toContain('%c')
		expect(badge).toContain('api/ui.ts:3')
		expect(badge).toContain('ℹ️')
		expect(badgeStyle).toMatch(/^background:#[0-9a-f]{6};color:#fff;/)
		expect(resetStyle).toBe('background:transparent;color:inherit;')
	})

	it('picks the colour deterministically from the module name', () => {
		const [a] = formatBrowserArgs(makeEntry({ module: 'api' }))
		const [b] = formatBrowserArgs(makeEntry({ module: 'api' }))
		const [c] = formatBrowserArgs(makeEntry({ module: 'worker' }))
		expect(a).toBe(b)
		expect(a).not.toBe(c)
	})

	it('appends structured error details after the style args', () => {
		const error = { name: 'TypeError', message: 'x is not a function' }
		const args = formatBrowserArgs(makeEntry({ error }))
		expect(args.at(-1)).toEqual(error)
	})

	it('appends data, trace context, then error in a deterministic order', () => {
		const data = { orderId: 42 }
		const error = { name: 'Error', message: 'boom' }
		const entry = makeEntry({ data, traceId: 'trace-1', operation: 'pay', error })
		const args = formatBrowserArgs(entry)

		expect(args).toHaveLength(6)
		expect(args[3]).toEqual(data)
		expect(args[4]).toEqual({ traceId: 'trace-1', operation: 'pay' })
		expect(args[5]).toEqual(error)
		// data without trace context still sits right after the styles
		const dataOnly = formatBrowserArgs(makeEntry({ data, error }))
		expect(dataOnly).toHaveLength(5)
		expect(dataOnly[3]).toEqual(data)
		expect(dataOnly[4]).toEqual(error)
	})

	it('includes trace-only or operation-only context objects and omits absent data', () => {
		const traceOnly = formatBrowserArgs(makeEntry({ traceId: 't-only' }))
		expect(traceOnly.slice(3)).toEqual([{ traceId: 't-only' }])
		const opOnly = formatBrowserArgs(makeEntry({ operation: 'boot' }))
		expect(opOnly.slice(3)).toEqual([{ operation: 'boot' }])
		const bare = formatBrowserArgs(makeEntry())
		expect(bare.slice(3)).toEqual([])
	})
})
