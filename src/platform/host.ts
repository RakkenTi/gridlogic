interface TauriInternals {
  core?: {
    invoke?: <T = unknown>(cmd: string, args?: Record<string, unknown>) => Promise<T>;
  };
}

declare global {
  interface Window {
    __TAURI__?: TauriInternals;
  }
}

export interface SaveTextFileOptions {
  defaultFileName: string;
  content: string;
  mimeType: string;
  filterName: string;
  extensions: string[];
}

export interface SaveTextFileResult {
  saved: boolean;
  canceled?: boolean;
  path?: string;
}

export interface OpenTextFileOptions {
  filterName: string;
  extensions: string[];
}

export interface OpenTextFileResult {
  canceled: boolean;
  content?: string;
  name?: string;
}

function getTauriInvoke():
  | (<T = unknown>(cmd: string, args?: Record<string, unknown>) => Promise<T>)
  | null {
  if (typeof window === 'undefined') return null;
  const invoke = window.__TAURI__?.core?.invoke;
  return typeof invoke === 'function' ? invoke : null;
}

export function isDesktopRuntime(): boolean {
  return getTauriInvoke() !== null;
}

function fallbackCopyText(text: string): boolean {
  if (typeof document === 'undefined' || !document.body) return false;
  const ta = document.createElement('textarea');
  ta.value = text;
  ta.setAttribute('readonly', '');
  ta.style.position = 'fixed';
  ta.style.opacity = '0';
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand('copy');
  } catch {
    ok = false;
  }
  document.body.removeChild(ta);
  return ok;
}

export async function copyTextToClipboard(text: string): Promise<boolean> {
  const invoke = getTauriInvoke();
  if (invoke) {
    try {
      await invoke<void>('write_clipboard', { text });
      return true;
    } catch {
      // Fall through to Web Clipboard / execCommand fallback
    }
  }

  if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text);
      return true;
    } catch {
      return fallbackCopyText(text);
    }
  }

  return fallbackCopyText(text);
}

export async function saveTextFile(opts: SaveTextFileOptions): Promise<SaveTextFileResult> {
  const invoke = getTauriInvoke();
  if (invoke) {
    const path = await invoke<string | null>('save_text_file', {
      defaultName: opts.defaultFileName,
      content: opts.content,
      filterName: opts.filterName,
      extensions: opts.extensions,
    });
    if (path === null) {
      return { saved: false, canceled: true };
    }
    return { saved: true, path };
  }

  const blob = new Blob([opts.content], { type: opts.mimeType });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = opts.defaultFileName;
  a.click();
  URL.revokeObjectURL(url);
  return { saved: true };
}

export async function openTextFile(opts: OpenTextFileOptions): Promise<OpenTextFileResult> {
  const invoke = getTauriInvoke();
  if (invoke) {
    const picked = await invoke<{ name: string; content: string } | null>('open_text_file', {
      filterName: opts.filterName,
      extensions: opts.extensions,
    });
    if (!picked) {
      return { canceled: true };
    }
    return {
      canceled: false,
      name: picked.name,
      content: picked.content,
    };
  }

  if (typeof document === 'undefined' || !document.body) {
    return { canceled: true };
  }

  return new Promise<OpenTextFileResult>((resolve) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = opts.extensions.map((ext) => `.${ext.replace(/^\./, '')}`).join(',');
    input.style.display = 'none';

    let settled = false;
    const cleanup = () => {
      input.remove();
    };

    const finish = (result: OpenTextFileResult) => {
      if (settled) return;
      settled = true;
      cleanup();
      resolve(result);
    };

    input.addEventListener('change', () => {
      const file = input.files?.[0];
      if (!file) {
        finish({ canceled: true });
        return;
      }
      file
        .text()
        .then((content) => finish({ canceled: false, name: file.name, content }))
        .catch(() => finish({ canceled: true }));
    });

    input.addEventListener('cancel', () => {
      finish({ canceled: true });
    });

    document.body.appendChild(input);
    input.click();
  });
}
