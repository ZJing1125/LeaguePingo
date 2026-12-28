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
