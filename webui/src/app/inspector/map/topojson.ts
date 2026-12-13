/**
 * Minimal TopoJSON -> GeoJSON geometry decoder.
 *
 * Supports the subset emitted by `world-atlas`: a quantized topology with
 * `arcs`, `transform` and Polygon / MultiPolygon geometries. This avoids pulling
 * in `topojson-client` while still giving us accurate country shapes.
 */

export type Ring = Array<[number, number]>;

export interface TopoGeometry {
  type: string;
  arcs?: unknown;
  id?: string;
  properties?: { name?: string };
}

export interface Topology {
  type: string;
  transform?: { scale: [number, number]; translate: [number, number] };
  arcs: number[][][];
  objects: Record<string, { type: string; geometries?: TopoGeometry[] }>;
}

export function decodeArcs(topo: Topology): Ring[] {
  const { scale, translate } = topo.transform ?? {
    scale: [1, 1],
    translate: [0, 0],
  };

  return topo.arcs.map((arc) => {
    let x = 0;
    let y = 0;
    return arc.map((point) => {
      x += point[0];
      y += point[1];
      return [x * scale[0] + translate[0], y * scale[1] + translate[1]] as [
        number,
        number,
      ];
    });
  });
}

function arcPoints(arcs: Ring[], index: number): Ring {
  if (index < 0) {
    const a = arcs[~index];
    return a.slice().reverse();
  }
  return arcs[index];
}

function stitch(arcs: Ring[], indices: number[]): Ring {
  const out: Ring = [];
  for (const idx of indices) {
    const pts = arcPoints(arcs, idx);
    // Skip the duplicated join point between consecutive arcs.
    for (let i = 0; i < pts.length; i++) {
      if (out.length > 0 && i === 0) {
        continue;
      }
      out.push(pts[i]);
    }
  }
  return out;
}

/** Returns a list of polygon rings (each ring is a closed path) for a geometry. */
export function geometryToRings(topo: Topology, geom: TopoGeometry): Ring[] {
  const arcs = decodeArcs(topo);

  if (geom.type === "Polygon") {
    const rings = (geom.arcs as number[][]) ?? [];
    return rings.map((indices) => stitch(arcs, indices));
  }

  if (geom.type === "MultiPolygon") {
    const polygons = (geom.arcs as number[][][]) ?? [];
    const out: Ring[] = [];
    for (const rings of polygons) {
      for (const indices of rings) {
        out.push(stitch(arcs, indices));
      }
    }
    return out;
  }

  return [];
}

/** Converts lon/lat to an equirectangular viewBox coordinate (0..width/height). */
export function project(
  lon: number,
  lat: number,
  width = 1000,
  height = 500,
): [number, number] {
  const x = ((lon + 180) / 360) * width;
  const y = ((90 - lat) / 180) * height;
  return [x, y];
}
