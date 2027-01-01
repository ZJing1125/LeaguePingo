import { gameAsset, championName } from '../gameAssets';

export function completedItems(raw?:string) {
  const result=new Map<number,string>();
  for(const pair of raw?.split(',')??[]) {
    const [champion,item]=pair.split(':').map(Number);
    if(champion && item) result.set(champion,gameAsset('items',item)?.name??'');
  }
  return result;
}

export function entries(value:string) {
  return (value.split(':')[1]??'').split(',').filter(Boolean).map(token=>{
    const id=parseInt(token,10);
    return {
      id,
      hero:gameAsset('champions',id)?.title || championName(id),
      self:token.includes('s'),
      surprise:token.includes('b'),
      expected:token.includes('e'),
    };
  });
}

// A repeated killer may be outside the confirmed push group. Keep the two
// identities distinct and never inflate the formation count.
export function focusGroup(row:string, target=0) {
  const heroes=entries(row);
  const count=row.startsWith('push:')?heroes.filter(h=>!h.expected).length:0;
  if(target) {
    const existing=heroes.findIndex(h=>h.id===target);
    if(existing<0) heroes.unshift(entries('push:'+target)[0]!);
    else if(existing>0) heroes.unshift(...heroes.splice(existing,1));
  }
  return {heroes,count};
}
