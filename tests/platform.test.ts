import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  copyTextToClipboard,
  isDesktopRuntime,
  openTextFile,
  saveTextFile,
} from '../src/platform/host';

describe('Platform host adapter', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('detects web vs Tauri desktop runtime', () => {
    expect(isDesktopRuntime()).toBe(false);

    vi.stubGlobal('window', {});
    expect(isDesktopRuntime()).toBe(false);

    vi.stubGlobal('window', {
      __TAURI__: {
        core: {
          invoke: vi.fn(),
        },
      },
    });
    expect(isDesktopRuntime()).toBe(true);
  });

  it('copies text using Tauri command when available and falls back to browser clipboard', async () => {
    const invoke = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('window', { __TAURI__: { core: { invoke } } });

    const okDesktop = await copyTextToClipboard('Echo("Hello");');
    expect(okDesktop).toBe(true);
    expect(invoke).toHaveBeenCalledWith('write_clipboard', { text: 'Echo("Hello");' });

    const failingInvoke = vi.fn().mockRejectedValue(new Error('native clipboard busy'));
    const writeText = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('window', { __TAURI__: { core: { invoke: failingInvoke } } });
    vi.stubGlobal('navigator', { clipboard: { writeText } });

    const okFallback = await copyTextToClipboard('fallback text');
    expect(okFallback).toBe(true);
    expect(failingInvoke).toHaveBeenCalledTimes(1);
    expect(writeText).toHaveBeenCalledWith('fallback text');

    vi.stubGlobal('window', {});
    const okWeb = await copyTextToClipboard('web text');
    expect(okWeb).toBe(true);
    expect(writeText).toHaveBeenCalledWith('web text');
  });

  it('saves files via native dialog in desktop mode and Blob download in web mode', async () => {
    const invoke = vi
      .fn()
      .mockResolvedValueOnce('/tmp/ship_script.cs')
      .mockResolvedValueOnce(null);
    vi.stubGlobal('window', { __TAURI__: { core: { invoke } } });

    const saved = await saveTextFile({
      defaultFileName: 'ship_script.cs',
      content: 'public void Main() {}',
      mimeType: 'text/plain;charset=utf-8',
      filterName: 'Space Engineers C# Script',
      extensions: ['cs'],
    });
    expect(saved).toEqual({ saved: true, path: '/tmp/ship_script.cs' });
    expect(invoke).toHaveBeenCalledWith('save_text_file', {
      defaultName: 'ship_script.cs',
      content: 'public void Main() {}',
      filterName: 'Space Engineers C# Script',
      extensions: ['cs'],
    });

    const canceled = await saveTextFile({
      defaultFileName: 'ship_script.cs',
      content: 'public void Main() {}',
      mimeType: 'text/plain;charset=utf-8',
      filterName: 'Space Engineers C# Script',
      extensions: ['cs'],
    });
    expect(canceled).toEqual({ saved: false, canceled: true });

    // Web mode fallback
    vi.stubGlobal('window', {});
    const anchor = { href: '', download: '', click: vi.fn() };
    vi.stubGlobal('document', {
      createElement: vi.fn().mockReturnValue(anchor),
    });
    const createObjectURL = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:mock-url');
    const revokeObjectURL = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});

    const webSaved = await saveTextFile({
      defaultFileName: 'gridlogic-blueprint.json',
      content: '{"name":"Test"}',
      mimeType: 'application/json;charset=utf-8',
      filterName: 'GridLogic Blueprint',
      extensions: ['json'],
    });

    expect(webSaved).toEqual({ saved: true });
    expect(createObjectURL).toHaveBeenCalledTimes(1);
    expect(anchor.href).toBe('blob:mock-url');
    expect(anchor.download).toBe('gridlogic-blueprint.json');
    expect(anchor.click).toHaveBeenCalledTimes(1);
    expect(revokeObjectURL).toHaveBeenCalledWith('blob:mock-url');
  });

  it('opens files via native dialog in desktop mode (selected and canceled)', async () => {
    const invoke = vi
      .fn()
      .mockResolvedValueOnce({ name: 'airlock.json', content: '{"name":"Airlock","blocks":[]}' })
      .mockResolvedValueOnce(null);
    vi.stubGlobal('window', { __TAURI__: { core: { invoke } } });

    const opened = await openTextFile({
      filterName: 'GridLogic Blueprint',
      extensions: ['json'],
    });
    expect(opened).toEqual({
      canceled: false,
      name: 'airlock.json',
      content: '{"name":"Airlock","blocks":[]}',
    });
    expect(invoke).toHaveBeenCalledWith('open_text_file', {
      filterName: 'GridLogic Blueprint',
      extensions: ['json'],
    });

    const canceled = await openTextFile({
      filterName: 'GridLogic Blueprint',
      extensions: ['json'],
    });
    expect(canceled).toEqual({ canceled: true });
  });
});
