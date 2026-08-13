/**
 * Clipboard helpers. `navigator.clipboard` works in the Electron renderer
 * (secure context); a legacy fallback covers plain-browser dev.
 */
export async function copyToClipboard(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return true;
    }
  } catch {
    // fall through to the legacy path
  }
  try {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    const ok = document.execCommand("copy");
    document.body.removeChild(textarea);
    return ok;
  } catch {
    return false;
  }
}

/**
 * Save content to a file. Uses the Electron native save dialog when the
 * preload bridge is present; otherwise falls back to a browser download.
 */
export async function saveTextFile(defaultName: string, content: string): Promise<{ saved: boolean; path?: string; canceled?: boolean; error?: string }> {
  const bridge = window.threadline;
  if (bridge) {
    try {
      return await bridge.saveFile(defaultName, content);
    } catch (err) {
      return { saved: false, error: err instanceof Error ? err.message : String(err) };
    }
  }
  try {
    const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = defaultName;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    return { saved: true, path: defaultName };
  } catch (err) {
    return { saved: false, error: err instanceof Error ? err.message : String(err) };
  }
}
