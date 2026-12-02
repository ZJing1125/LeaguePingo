import type { Screen, Rectangle } from 'electron';

export function fit(screen: Screen, bounds: Rectangle, minimum = {width:28,height:200}): Rectangle {
  const work = screen.getDisplayMatching(bounds).workArea;
  const width = Math.min(work.width,Math.max(minimum.width,bounds.width));
  const height = Math.min(work.height,Math.max(minimum.height,bounds.height));
  return {x:Math.max(work.x,Math.min(bounds.x,work.x+work.width-width)),y:Math.max(work.y,Math.min(bounds.y,work.y+work.height-height)),width,height};
}

export function dock(screen: Screen, physical: Rectangle, width: number, collapsed: boolean) {
  const client = process.platform === 'win32' ? screen.screenToDipRect(null,physical) : physical;
  const work = screen.getDisplayMatching(client).workArea;
  const left = client.x-work.x;
  const right = work.x+work.width-client.x-client.width;
  const side = left >= width ? 'left' : right >= width ? 'right' : left >= right ? 'left' : 'right';
  const rail = collapsed || Math.max(left,right) < width;
  const size = rail ? 28 : width;
  const x = side === 'left' ? client.x-size : client.x+client.width;
  const height = Math.min(client.height,work.height);
  return {bounds:{x:Math.max(work.x,Math.min(x,work.x+work.width-size)),y:Math.max(work.y,Math.min(client.y,work.y+work.height-height)),width:size,height},side,collapsed:rail};
}

export function panel(screen: Screen): Rectangle {
  const work = screen.getDisplayNearestPoint(screen.getCursorScreenPoint()).workArea;
  const width = Math.min(1100,work.width), height = Math.min(640,work.height);
  return {x:work.x+Math.floor((work.width-width)/2),y:work.y+Math.floor((work.height-height)/2),width,height};
}
