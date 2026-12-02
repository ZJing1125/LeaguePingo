'use strict';
const status = document.getElementById('status');
window.leaguepingo.subscribe(async event => {
  if (event.topic === 'transport.ready') {
    try {
      const data = await window.leaguepingo.bootstrap();
      status.textContent = data.snapshot.connected ? '客户端已连接' : '等待英雄联盟客户端';
    } catch { status.textContent = '本地服务连接失败'; }
  } else if (event.topic === 'engine.snapshot') {
    status.textContent = event.payload.connected ? '客户端已连接' : '等待英雄联盟客户端';
  } else if (event.topic === 'transport.disconnected') {
    status.textContent = '本地服务连接已断开';
  }
});
