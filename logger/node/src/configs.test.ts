import { existsSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { describe, expect, it } from 'vitest'
import { nocturnaLoggerRules } from '../configs/eslint.flat.js'

/**
 * Pins the public contract of the shipped `@nocturna/logger/configs`
 * export. If `configs/eslint.flat.js` changes, this test (and the
 * hand-maintained `eslint.flat.d.ts`) must be updated together.
 */
describe('nocturnaLoggerRules (§14.4 config contract)', () => {
	it('exports a single flat-config segment', () => {
		expect(Array.isArray(nocturnaLoggerRules)).toBe(true)
		expect(nocturnaLoggerRules).toHaveLength(1)
	})

	it('bans empty catch blocks', () => {
		expect(nocturnaLoggerRules[0]!.rules['no-empty']).toEqual(['error', { allowEmptyCatch: false }])
	})

	it('requires every caught error to be used', () => {
		expect(nocturnaLoggerRules[0]!.rules['@typescript-eslint/no-unused-vars']).toEqual([
			'error',
			{ caughtErrors: 'all' }
		])
	})

	it('bans console in consumer code', () => {
		expect(nocturnaLoggerRules[0]!.rules['no-console']).toEqual(['error', { allow: [] }])
	})
})

describe('@nocturna/logger/configs/biome.json subpath export', () => {
	const pkg = JSON.parse(readFileSync(new URL('../package.json', import.meta.url), 'utf8')) as {
		exports: Record<string, unknown>
	}

	it('declares ./configs/biome.json alongside ./configs and .', () => {
		expect(pkg.exports['./configs/biome.json']).toBe('./configs/biome.json')
		expect(pkg.exports['./configs']).toBeDefined()
		expect(pkg.exports['.']).toBeDefined()
	})

	it('resolves through package exports and ships the §8.1 / §14.4 settings', () => {
		const require = createRequire(import.meta.url)
		const resolved = require.resolve('@nocturna/logger/configs/biome.json')
		expect(existsSync(resolved)).toBe(true)
		const biome = JSON.parse(readFileSync(resolved, 'utf8')) as {
			linter: { enabled: boolean }
			formatter: { lineWidth: number }
		}
		expect(biome.linter.enabled).toBe(true)
		expect(biome.formatter.lineWidth).toBe(100)
	})
})
