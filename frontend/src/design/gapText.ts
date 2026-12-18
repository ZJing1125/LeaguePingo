import type { GapFact } from '../composables/useLiveGame';
import { uiText } from '../uiText';

const copy = uiText.rankedEvidence;
const signed = (value:number) => value>0 ? '+'+value : String(value);
function change(code:NonNullable<GapFact['movement']>,end:number) {
  return code==='flat' && end===0 ? copy.tied : copy.movement[code];
}

export function desktopGap(fact:GapFact) {
  if (!fact.known) return copy.unknown;
  if (!fact.comparable) return signed(fact.end);
  const span=copy.change(signed(fact.start),signed(fact.end));
  return fact.movement ? change(fact.movement,fact.end)+' · '+span : span;
}

// The host validated the code and endpoints. Keep the HUD row short even
// in the two-column layout. The expanded desktop view retains both values.
export function quickGap(row:string) {
  const parts=row.split(':');
  const code=parts[1] as NonNullable<GapFact['movement']>;
  const end=Number(parts[3]);
  return change(code,end)+' · '+signed(end);
}
