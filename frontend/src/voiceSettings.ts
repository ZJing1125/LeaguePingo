import type { Voice, VoiceRule } from "../bindings/leaguepingo/internal/settings/models";

export const categories = ["resource", "personal", "item", "situation", "positive", "mayhem"] as const;
export const permissions = ["enabled", "unknown", "combat"] as const;
type Category = typeof categories[number];

export function togglePermission(voice: Voice, category: Category, flag: keyof VoiceRule): Voice {
  const rule = voice[category];
  return { ...voice, [category]: { ...rule, [flag]: !rule[flag] } };
}

export function canPreview(voice: Voice) {
  return !voice.muted && voice.volume > 0;
}
