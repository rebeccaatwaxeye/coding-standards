<?php

declare(strict_types=1);

namespace Nocturna\Logger\Tests;

use Nocturna\Logger\Entry;
use Nocturna\Logger\Formatter;
use PHPUnit\Framework\TestCase;

/** Parity fixtures — ../../parity-fixtures.json is the canonical source,
 * shared by every language's format suite (§14.9). Assertions against it are
 * byte-for-byte; language-specific extras live at the bottom.
 */
final class FormatterTest extends TestCase
{
    private static array $fixtures;

    public static function setUpBeforeClass(): void
    {
        self::$fixtures = json_decode(
            (string) file_get_contents(__DIR__.'/../../parity-fixtures.json'),
            true,
            flags: JSON_THROW_ON_ERROR
        );
    }

    private function fixtureEntry(array $case): array
    {
        $entry = Entry::make(
            timestamp: self::$fixtures['base']['timestamp'],
            level: $case['level'],
            module: self::$fixtures['base']['module'],
            message: self::$fixtures['base']['message'],
        );
        foreach (['location', 'traceId', 'operation', 'data', 'error'] as $key) {
            if (array_key_exists($key, $case)) {
                $entry[$key] = $case[$key];
            }
        }

        return $entry;
    }

    private function baseEntry(string $level = 'INFO', array $overrides = []): array
    {
        $entry = Entry::make(
            timestamp: self::$fixtures['base']['timestamp'],
            level: $level,
            module: self::$fixtures['base']['module'],
            message: self::$fixtures['base']['message'],
        );

        return array_merge($entry, $overrides);
    }

    // ---- plain text — parity fixtures ----

    public function testPlainTextParityFixtures(): void
    {
        foreach (self::$fixtures['plain_text'] as $case) {
            $this->assertSame($case['expected'], Formatter::formatPlainText($this->fixtureEntry($case)), $case['name']);
        }
    }

    // ---- json — parity fixtures ----

    public function testJsonParityFixtures(): void
    {
        foreach (self::$fixtures['json'] as $case) {
            $this->assertSame($case['expected'], Formatter::formatJson($this->fixtureEntry($case)), $case['name']);
        }
    }

    // ---- ansi — parity fixtures ----

    public function testAnsiWrapsTimestampInDimCodes(): void
    {
        $this->assertStringContainsString(
            self::$fixtures['ansi']['dim_timestamp'],
            Formatter::formatAnsi($this->baseEntry())
        );
    }

    public function testAnsiMapsEachLevelToColourAndIcon(): void
    {
        foreach (self::$fixtures['ansi']['levels'] as $case) {
            $line = Formatter::formatAnsi($this->baseEntry($case['level']));
            $this->assertStringContainsString($case['ansi'], $line, 'missing colour for '.$case['level']);
            $this->assertStringContainsString($case['icon'], $line, 'missing icon for '.$case['level']);
        }
    }

    public function testAnsiBoldsTheModuleTag(): void
    {
        $bold = self::$fixtures['ansi']['bold_module_with_location'];
        $this->assertStringContainsString(
            $bold['expected'],
            Formatter::formatAnsi($this->baseEntry('INFO', ['location' => $bold['location']]))
        );
    }

    // ---- language-specific extras (not part of the shared fixtures) ----

    public function testJsonOmitsOptionalFieldsWhenAbsent(): void
    {
        $decoded = json_decode(Formatter::formatJson($this->baseEntry()), true);
        $this->assertArrayNotHasKey('loc', $decoded);
        $this->assertArrayNotHasKey('traceId', $decoded);
        $this->assertArrayNotHasKey('op', $decoded);
        $this->assertArrayNotHasKey('data', $decoded);
        $this->assertArrayNotHasKey('error', $decoded);
    }

    // ---- entry helpers ----

    public function testNormaliseErrorShapesPayloads(): void
    {
        // dataclass-ish array keeps only canonical keys
        $entry = Entry::make('ts', 'INFO', 'api', 'm', error: [
            'name' => 'E', 'message' => 'm', 'password' => 'p',
        ]);
        $this->assertSame('m', $entry['error']['message']);
        $this->assertArrayNotHasKey('password', $entry['error']);

        // real exception -> stack preserved
        try {
            throw new \DomainException('k');
        } catch (\DomainException $e) {
            $entry = Entry::make('ts', 'INFO', 'api', 'm', error: $e);
        }
        $this->assertSame('DomainException', $entry['error']['name']);
        $this->assertStringContainsString('k', $entry['error']['stack']);

        // strings and other values wrap
        $this->assertSame(['name' => 'Error', 'message' => 'oops'], Entry::normaliseError('oops'));
        $this->assertSame(['name' => 'Error', 'message' => '42'], Entry::normaliseError(42));
        $this->assertNull(Entry::normaliseError(null));
    }

    public function testFormatMessageCoercion(): void
    {
        $this->assertSame('', Entry::formatMessage(null));
        $this->assertSame('text', Entry::formatMessage('text'));
        $this->assertSame('42', Entry::formatMessage(42));
        $this->assertSame('{"a":1}', Entry::formatMessage(['a' => 1]));
        try {
            throw new \RuntimeException('bad');
        } catch (\RuntimeException $e) {
            $this->assertSame('bad', Entry::formatMessage($e));
        }
    }
}
