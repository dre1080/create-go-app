import { describe, expect, test } from 'bun:test';
import { suggestEmailCorrection } from './mailcheck.js';

describe('suggestEmailCorrection', () => {
  test('detects common domain typo', () => {
    expect(suggestEmailCorrection('user@gmial.com')).toBe('user@gmail.com');
  });

  test('ignores valid domain', () => {
    expect(suggestEmailCorrection('user@gmail.com')).toBe('');
  });
});
