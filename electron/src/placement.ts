import type { Screen, Rectangle } from 'electron';

export function fit(screen: Screen, bounds: Rectangle, minimum = {width:28,height:200}): Rectangle {
  const work = screen.getDisplayMatching(bounds).workArea;
  const width = Math.min(work.width,Math.max(minimum.width,bounds.width));
  const height = Math.min(work.height,Math.max(minimum.height,bounds.height));
  return {x:Math.max(work.x,Math.min(bounds.x,work.x+work.width-width)),y:Math.max(work.y,Math.min(bounds.y,work.y+work.height-height)),width,height};
}

export function dock(screen: Screen, physical: Rectangle, width: number, collapsed: boolean, railWidth = 28) {
  const client = process.platform === 'win32' ? screen.screenToDipRect(null,physical) : physical;
  const work = screen.getDisplayMatching(client).workArea;
  const left = client.x-work.x;
  const right = work.x+work.width-client.x-client.width;
  const side = left >= width ? 'left' : right >= width ? 'right' : left >= right ? 'left' : 'right';
  const rail = collapsed || Math.max(left,right) < width;
  const size = rail ? railWidth : width;
  const x = side === 'left' ? client.x-size : client.x+client.width;
  const height = Math.min(client.height,work.height);
  return {bounds:{x:Math.max(work.x,Math.min(x,work.x+work.width-size)),y:Math.max(work.y,Math.min(client.y,work.y+work.height-height)),width:size,height},side,collapsed:rail};
}

export function panel(screen: Screen): Rectangle {
  const work = screen.getDisplayNearestPoint(screen.getCursorScreenPoint()).workArea;
  const width = Math.min(960,work.width), height = Math.min(640,work.height);
  return {x:work.x+Math.floor((work.width-width)/2),y:work.y+Math.floor((work.height-height)/2),width,height};
}

// Use the verified game client, never the cursor or saved interactive panel.
// Keep the small native surface and the CSS content anchored to the same point.
export function gameHUD(screen: Screen, physical: Rectangle, mode: 'hold' | 'caption'): Rectangle | undefined {
  if (!physical.width || !physical.height) return;
  const game = screen.screenToDipRect?.(null, physical) ?? physical;
  const display = screen.getDisplayMatching(game).bounds;
  const { x, y, width, height } = game;
  // A window spanning displays with different scale factors has no single
  // reliable transform. Wait until it is fully inside one display.
  if (width < 480 || height < 320 || x < display.x || y < display.y ||
      x + width > display.x + display.width || y + height > display.y + display.height) return;
  const caption = mode === 'caption';
  const w = caption ? 440 : Math.max(360, Math.round(width * .58)) + 40;
  const h = caption ? 200 : Math.min(480, height);
  // Caption CSS already offsets the text by 1.4% / 19% within the surface.
  return {
    x: x + Math.round((width - w) * (caption ? .014 : .5)),
    y: y + Math.round((height - h) * (caption ? .19 : .5)),
    width: w, height: h,
  };
}

// Both rectangles must fit unambiguously on separate physical displays.
// BrowserWindow bounds are in DIP. The native game probe reports pixels.
export function separateDisplays(screen: Screen, main: Rectangle, physical: Rectangle): boolean {
  try {
    const game = screen.screenToDipRect(null, physical);
    const displays = screen.getAllDisplays();
    function owner(rect: Rectangle) {
      if (!(rect.width > 0 && rect.height > 0)) return;
      const matches = displays.filter(({bounds:b}) => rect.x >= b.x && rect.y >= b.y &&
        rect.x + rect.width <= b.x + b.width && rect.y + rect.height <= b.y + b.height);
      return matches.length === 1 ? matches[0] : undefined;
    }
    const a = owner(main), b = owner(game);
    return !!a && !!b && a.id !== b.id && (main.x + main.width <= game.x || game.x + game.width <= main.x ||
      main.y + main.height <= game.y || game.y + game.height <= main.y);
  } catch { return false; }
}
