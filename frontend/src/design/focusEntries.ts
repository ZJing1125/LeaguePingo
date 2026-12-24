import { gameAsset, championName } from '../gameAssets';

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
