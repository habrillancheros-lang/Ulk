import { describe, it, expect } from 'vitest';
import { PRIORITY_MAP } from '../src/types/index.js';

describe('PRIORITY_MAP', () => {
  it('maps P0 to critical', () => {
    expect(PRIORITY_MAP.P0).toBe('critical');
  });

  it('maps P1 to high', () => {
    expect(PRIORITY_MAP.P1).toBe('high');
  });

  it('maps P2 to medium', () => {
    expect(PRIORITY_MAP.P2).toBe('medium');
  });

  it('maps P3 to low', () => {
    expect(PRIORITY_MAP.P3).toBe('low');
  });

  it('covers all four priority levels', () => {
    expect(Object.keys(PRIORITY_MAP)).toHaveLength(4);
  });
});
