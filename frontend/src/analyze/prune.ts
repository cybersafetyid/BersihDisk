import type { Ring } from "./Sunburst";
import { isInside } from "../lib/paths";

/** Takes deleted paths out of the listed folders, so the folders above the one
 * that is measured again do not keep showing space that is gone. */
export function pruneRings(rings: Ring[], gone: string[], sizeOf: (path: string) => number): Ring[] {
  const top = gone.filter((g) => !gone.some((o) => o !== g && isInside(g, o)));
  const isGone = (path: string) => top.some((g) => path === g || isInside(path, g));
  const lost = (dir: string) => top.reduce((sum, g) => (isInside(g, dir) ? sum + sizeOf(g) : sum), 0);

  return rings
    .filter((r) => !isGone(r.path))
    .map((r) => ({
      ...r,
      totalBytes: Math.max(0, r.totalBytes - lost(r.path)),
      entries: r.entries
        .filter((e) => !isGone(e.path))
        .map((e) => ({ ...e, size: Math.max(0, e.size - lost(e.path)) }))
        .sort((x, y) => y.size - x.size),
    }));
}
