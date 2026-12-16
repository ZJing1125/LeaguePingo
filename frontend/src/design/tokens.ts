/**
 * Typed LeaguePingo design invariants mirroring tokens.css.
 * Used by refactored Vue modules and unit/visual regression tests.
 */

export type ThemeMode = 'dark' | 'light';

export const U3_GEOMETRY = Object.freeze({
  captionTopPercent: 19,
  captionLeftPercent: 1.4,
  quickViewWidthCqw: 58,
  allowBackdropBlur: false,
} as const);

export const DESKTOP_BREAKPOINTS = Object.freeze({
  fullRailMinPx: 1081,
  compactRailMinPx: 721,
  fullRailWidthPx: 218,
  compactRailWidthPx: 62,
  companionWidthPx: 324,
  companionCollapsedWidthPx: 44,
} as const);

export const MOTION_TIMING = Object.freeze({
  instantMs: 0,
  pressMs: 140,
  panelMs: 180,
  easing: 'cubic-bezier(0.2, 0, 0, 1)',
} as const);

export const FORMAL_HOTKEY_POLICY = Object.freeze({
  defaultHoldKey: 'Backquote',
  discouragedKeys: ['Space'] as readonly string[],
  conflictMessage(code: string): string | null {
    if (code === 'Space') {
      return '空格为游戏原生视角回中键，不建议作为正式默认快捷键';
    }
    return null;
  },
} as const);

export function resolveDesktopRailMode(viewportWidth: number): 'full' | 'compact' | 'minimal' {
  if (viewportWidth >= DESKTOP_BREAKPOINTS.fullRailMinPx) return 'full';
  if (viewportWidth >= DESKTOP_BREAKPOINTS.compactRailMinPx) return 'compact';
  return 'minimal';
}
