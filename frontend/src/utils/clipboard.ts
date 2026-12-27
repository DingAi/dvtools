import { Clipboard } from '@wailsio/runtime'

/**
 * Copy plain text to the clipboard.
 * Prefers the Wails runtime clipboard bridge; falls back to browser APIs when the
 * page is opened outside the desktop shell (e.g. plain Vite dev server).
 */
export async function copyText(text: string): Promise<boolean> {
  try {
    await Clipboard.SetText(text)
    return true
  } catch {
    // Fall through to browser clipboard implementations.
  }

  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Fall through to the legacy execCommand path.
  }

  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.style.position = 'fixed'
    textarea.style.top = '-9999px'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.focus()
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch {
    return false
  }
}

/** Join rows as TSV so the result can be pasted straight into Excel. */
export function toTSV(headers: string[], rows: string[][]): string {
  const all = [headers, ...rows]
  return all
    .map((row) =>
      row
        .map((cell) => {
          const value = cell ?? ''
          return /[\t\r\n"]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value
        })
        .join('\t'),
    )
    .join('\r\n')
}
