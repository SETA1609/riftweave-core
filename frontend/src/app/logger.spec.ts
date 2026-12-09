// The logger (FE_S18_02): a message below the environment's level is dropped.
import { describe, expect, it, vi } from 'vitest';
import { createLogger } from './logger';

describe('the logger', () => {
  it('writes a message at or above its level and drops the rest', () => {
    const sink = { debug: vi.fn(), info: vi.fn(), warn: vi.fn(), error: vi.fn() };
    const log = createLogger('warn', sink);
    log.debug('a');
    log.info('b');
    log.warn('c');
    log.error('d');
    expect([sink.debug.mock.calls.length, sink.info.mock.calls.length, sink.warn.mock.calls.length, sink.error.mock.calls.length]).toEqual([0, 0, 1, 1]);
  });

  it('writes everything at debug', () => {
    const sink = { debug: vi.fn(), info: vi.fn(), warn: vi.fn(), error: vi.fn() };
    const log = createLogger('debug', sink);
    log.debug('a');
    expect(sink.debug).toHaveBeenCalledWith('a');
  });
});
