const { cpSync } = require('node:fs');
const { join } = require('node:path');
cpSync(join(__dirname, '..', 'renderer'), join(__dirname, '..', 'dist', 'renderer'), { recursive: true });
