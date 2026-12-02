// A guide attribution may open in the system browser. It never navigates a
// privileged renderer or accepts file/custom protocols, credentials or ports.
export function externalGuideURL(raw: string): string | undefined {
  try {
    const url=new URL(raw);
    if (url.protocol !== 'https:' || url.hostname !== 'op.gg' || url.port || url.username || url.password || !/^\/zh-cn\/lol\/(champions|modes)\//.test(url.pathname)) return;
    return url.href;
  } catch { return; }
}
