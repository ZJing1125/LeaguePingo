import { isDeepStrictEqual } from 'node:util';

export function catalogChanges(file, before, after) {
  const changes = {};
  for (const id of new Set([...Object.keys(before), ...Object.keys(after)])) {
    if (!Object.hasOwn(before, id)) changes[id] = ['added'];
    else if (!Object.hasOwn(after, id)) changes[id] = ['removed'];
    else if (!isDeepStrictEqual(before[id], after[id])) {
      const fields = new Set([...Object.keys(before[id]), ...Object.keys(after[id])]);
      // Champion records repeat the release version even when gameplay data is identical.
      const changed = [...fields].filter(key =>
        !(file === 'en_US/champion' && key === 'version') &&
        !isDeepStrictEqual(before[id][key], after[id][key]));
      if (changed.length) changes[id] = changed;
    }
  }
  return changes;
}
