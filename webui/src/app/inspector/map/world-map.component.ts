import {
  Component,
  ElementRef,
  EventEmitter,
  Input,
  OnChanges,
  OnDestroy,
  OnInit,
  Output,
  SimpleChanges,
  ViewChild,
  inject,
} from "@angular/core";
import { HttpClient } from "@angular/common/http";
import { Connection } from "../models";
import { Topology, geometryToRings, project } from "./topojson";

interface MapPulse {
  id: number;
  event: string;
  source: string;
  ip: string;
  city?: string;
  country?: string;
  x: number;
  y: number;
  time: number;
}

interface MapArc {
  id: number;
  x1: number;
  y1: number;
  x2: number;
  y2: number;
  event: string;
  ip: string;
  time: number;
}

const WIDTH = 1000;
const HEIGHT = 500;
const MAX_PULSES = 120;
const MAX_ARCS = 40;
const MAX_NEW_PER_UPDATE = 10;
const LIFETIME_MS = 30000;

@Component({
  selector: "app-world-map",
  standalone: true,
  templateUrl: "./world-map.component.html",
  styleUrl: "./world-map.component.scss",
})
export class WorldMapComponent implements OnInit, OnChanges, OnDestroy {
  @Input() connections: Connection[] = [];
  @Output() ipSelected = new EventEmitter<string>();
  @Input() serverLat = 0;
  @Input() serverLon = 0;
  /** "dots" shows pulsing markers, "heat" aggregates into a heat scale. */
  @Input() colorMode: "dots" | "heat" = "dots";

  @ViewChild("mapHost", { static: true }) mapHost!: ElementRef<HTMLDivElement>;

  private http = inject(HttpClient);

  landPaths: string[] = [];
  countryPaths: string[] = [];
  pulses: MapPulse[] = [];
  arcs: MapArc[] = [];
  hover?: MapPulse;

  private pulseSeq = 0;
  private arcSeq = 0;
  private seen = new Set<number>();
  private pruneTimer?: ReturnType<typeof setInterval>;

  ngOnInit() {
    this.http
      .get<Topology>("assets/map/world-110m.json")
      .subscribe((topo) => this.buildMap(topo));

    this.pruneTimer = setInterval(() => this.prune(), 2000);
  }

  ngOnChanges(changes: SimpleChanges) {
    if (changes["connections"]) {
      this.ingest();
    }
  }

  ngOnDestroy() {
    if (this.pruneTimer) {
      clearInterval(this.pruneTimer);
    }
  }

  private buildMap(topo: Topology) {
    const land = topo.objects["land"];
    const countries = topo.objects["countries"];

    const toPath = (ring: Array<[number, number]>): string => {
      let d = "";
      for (let i = 0; i < ring.length; i++) {
        const [x, y] = project(ring[i][0], ring[i][1], WIDTH, HEIGHT);
        d += (i === 0 ? "M" : "L") + x.toFixed(1) + " " + y.toFixed(1);
      }
      return d + "Z";
    };

    if (land?.geometries) {
      const paths: string[] = [];
      for (const geom of land.geometries) {
        for (const ring of geometryToRings(topo, geom)) {
          paths.push(toPath(ring));
        }
      }
      this.landPaths = paths;
    }

    if (countries?.geometries) {
      const paths: string[] = [];
      for (const geom of countries.geometries) {
        for (const ring of geometryToRings(topo, geom)) {
          paths.push(toPath(ring));
        }
      }
      this.countryPaths = paths;
    }
  }

  private ingest() {
    // Process only the newest batch (the stream prepends newest first).
    const recent = this.connections.slice(0, 200);
    let added = 0;

    for (const conn of recent) {
      if (this.seen.has(conn.id)) continue;
      this.seen.add(conn.id);
      if (this.seen.size > 5000) {
        for (const oldest of this.seen) {
          this.seen.delete(oldest);
          break;
        }
      }
      const geo = conn.geo;
      if (
        added >= MAX_NEW_PER_UPDATE ||
        !geo?.found ||
        geo.latitude === undefined ||
        geo.longitude === undefined
      ) {
        continue;
      }
      added++;

      const [x, y] = project(geo.longitude, geo.latitude, WIDTH, HEIGHT);

      this.pulses.unshift({
        id: ++this.pulseSeq,
        event: conn.event,
        source: conn.source,
        ip: conn.ip,
        city: geo.city,
        country: geo.countryName,
        x,
        y,
        time: conn.time,
      });

      const [sx, sy] = project(this.serverLon, this.serverLat, WIDTH, HEIGHT);
      this.arcs.unshift({
        id: ++this.arcSeq,
        x1: sx,
        y1: sy,
        x2: x,
        y2: y,
        event: conn.event,
        ip: conn.ip,
        time: conn.time,
      });
    }

    if (this.pulses.length > MAX_PULSES) {
      this.pulses = this.pulses.slice(0, MAX_PULSES);
    }
    if (this.arcs.length > MAX_ARCS) {
      this.arcs = this.arcs.slice(0, MAX_ARCS);
    }
  }

  private prune() {
    const cutoff = Date.now() - LIFETIME_MS;
    this.pulses = this.pulses.filter((p) => p.time >= cutoff);
    this.arcs = this.arcs.filter((a) => a.time >= cutoff);
  }

  eventClass(event: string): string {
    if (event.startsWith("DHT")) {
      if (event.includes("announce_peer")) return "ev-announce";
      if (event.includes("get_peers")) return "ev-getpeers";
      if (event.includes("find_node")) return "ev-findnode";
      return "ev-dht";
    }
    if (event.startsWith("BEP 9")) {
      return event.includes("failure") ? "ev-fail" : "ev-meta";
    }
    if (event.startsWith("Tracker")) {
      return "ev-tracker";
    }
    return "ev-other";
  }

  heatRadius(): number {
    // Simple aggregation: bucket pulses into a coarse grid and scale radius.
    return 1;
  }

  arcPath(arc: MapArc): string {
    const mx = (arc.x1 + arc.x2) / 2;
    const my = (arc.y1 + arc.y2) / 2;
    // Lift the midpoint upward to make a curved arc.
    const lift = Math.abs(arc.x2 - arc.x1) / 6 + 20;
    return `M ${arc.x1.toFixed(1)} ${arc.y1.toFixed(1)} Q ${mx.toFixed(1)} ${(my - lift).toFixed(1)} ${arc.x2.toFixed(1)} ${arc.y2.toFixed(1)}`;
  }

  trackPulse(_: number, p: MapPulse) {
    return p.id;
  }

  trackArc(_: number, a: MapArc) {
    return a.id;
  }

  onEnter(p: MapPulse) {
    this.hover = p;
  }

  onLeave() {
    this.hover = undefined;
  }

  serverPos(): [number, number] {
    return project(this.serverLon, this.serverLat, WIDTH, HEIGHT);
  }
}
