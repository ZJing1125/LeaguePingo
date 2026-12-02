export interface RendererEvent { name: string; data: unknown; sender?: string }

// Hidden windows keep only the latest state. Player recoveries are keyed by
// player, so one late profile cannot erase every other player's update.
export class RendererMessages {
  private values = new Map<string,RendererEvent>();
  add(event: RendererEvent) {
    let key=event.name;
    if (event.name === 'leaguepingo:player-updated') {
      const identity=(event.data as {key?:unknown})?.key;
      if (typeof identity !== 'string') return;
      key += ':'+identity;
      const players=[...this.values.keys()].filter(value=>value.startsWith('leaguepingo:player-updated:'));
      if (!this.values.has(key) && players.length >= 64) this.values.delete(players[0]);
    }
    this.values.set(key,event);
  }
  flush(send: (event:RendererEvent)=>void) {
    for (const event of this.values.values()) send(event);
    this.values.clear();
  }
}
