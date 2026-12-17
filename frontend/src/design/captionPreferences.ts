// Read once when a new resident caption is mounted. Storage events must not
// add or reorder rows while the player is fighting.
const key = 'leaguepingo.caption.rows.v1';
export function readCaptionRows() {
  try {
    const mask = localStorage.getItem(key);
    if (mask && /^[01]{2}$/.test(mask)) return { resource:mask[0]==='1', item:mask[1]==='1' };
  } catch { /* Restricted storage uses the candidate defaults. */ }
  return { resource:true, item:true };
}

export function saveCaptionRows(value: ReturnType<typeof readCaptionRows>) {
  localStorage.setItem(key, String(Number(value.resource)) + Number(value.item));
}
