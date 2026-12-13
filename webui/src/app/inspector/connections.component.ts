import {
  ChangeDetectorRef,
  Component,
  NgZone,
  OnDestroy,
  OnInit,
  ViewChild,
  inject,
} from "@angular/core";
import { CommonModule, DatePipe, DecimalPipe } from "@angular/common";
import { FormsModule } from "@angular/forms";
import {
  CdkVirtualScrollViewport,
  ScrollingModule,
} from "@angular/cdk/scrolling";
import { Subscription, retry } from "rxjs";
import { InspectorApi } from "./inspector-api.service";
import { Connection, CrawlMetrics } from "./models";
import { WorldMapComponent } from "./map/world-map.component";
import { IpInspectorComponent } from "./ip-inspector.component";
import { mergeNewestById } from "./live-feed";

const MAX_ROWS = 1500;

@Component({
  selector: "app-connections-tab",
  standalone: true,
  imports: [
    CommonModule,
    DatePipe,
    DecimalPipe,
    FormsModule,
    ScrollingModule,
    WorldMapComponent,
    IpInspectorComponent,
  ],
  templateUrl: "./connections.component.html",
  styleUrl: "./connections.component.scss",
})
export class ConnectionsComponent implements OnInit, OnDestroy {
  private api = inject(InspectorApi);
  private cdr = inject(ChangeDetectorRef);
  private zone = inject(NgZone);
  @ViewChild(CdkVirtualScrollViewport) viewport?: CdkVirtualScrollViewport;

  connections: Connection[] = [];
  filtered: Connection[] = [];

  eventFilter = "";
  textFilter = "";
  sourceFilter: "all" | "dht" | "tracker" = "all";

  paused = false;
  colorMode: "dots" | "heat" = "dots";

  trafficHeight = 40; // percent of the page

  selectedIP?: string;

  metrics?: CrawlMetrics;

  feedError = "";
  private pending: Connection[] = [];
  private subscriptions = new Subscription();
  private flushTimer?: ReturnType<typeof setInterval>;
  private metricsTimer?: ReturnType<typeof setInterval>;

  ngOnInit() {
    this.subscriptions.add(
      this.api.connections({ limit: 400 }).subscribe({
        next: (res) => {
          this.connections = mergeNewestById(
            this.connections,
            res.connections,
            MAX_ROWS,
          );
          this.applyFilters();
        },
        error: () => (this.feedError = "Could not load traffic history."),
      }),
    );

    this.subscriptions.add(
      this.api
        .connectionStream((status) => {
          this.feedError =
            status === "reconnecting" ? "Traffic stream reconnecting." : "";
        })
        .pipe(retry({ delay: 3000 }))
        .subscribe((conn) => {
          if (this.paused) return;
          this.pending.push(conn);
          if (this.pending.length > MAX_ROWS) this.pending.shift();
        }),
    );
    this.zone.runOutsideAngular(() => {
      this.flushTimer = setInterval(() => {
        if (!this.pending.length) return;
        const batch = this.pending.splice(0);
        this.zone.run(() => {
          if (this.paused) return;
          this.connections = mergeNewestById(this.connections, batch, MAX_ROWS);
          this.applyFilters();
        });
      }, 500);
    });

    this.loadMetrics();
    this.metricsTimer = setInterval(() => this.loadMetrics(), 3000);
  }

  ngOnDestroy() {
    this.subscriptions.unsubscribe();
    if (this.flushTimer) clearInterval(this.flushTimer);
    if (this.metricsTimer) clearInterval(this.metricsTimer);
  }

  private loadMetrics() {
    this.api.stats().subscribe((m) => {
      this.metrics = m;
      this.cdr.markForCheck();
    });
  }

  applyFilters() {
    const text = this.textFilter.trim().toLowerCase();
    this.filtered = this.connections.filter((c) => {
      if (this.sourceFilter !== "all" && c.source !== this.sourceFilter)
        return false;
      if (this.eventFilter && c.event !== this.eventFilter) return false;
      if (!text) return true;
      return (
        c.ip.toLowerCase().includes(text) ||
        (c.torrentName ?? "").toLowerCase().includes(text) ||
        (c.infoHash ?? "").toLowerCase().includes(text) ||
        (c.geo?.city ?? "").toLowerCase().includes(text) ||
        (c.geo?.isp ?? "").toLowerCase().includes(text) ||
        (c.geo?.countryName ?? "").toLowerCase().includes(text)
      );
    });
  }

  selectIP(ip: string) {
    this.selectedIP = ip;
  }

  closeInspector() {
    this.selectedIP = undefined;
  }

  togglePause() {
    this.paused = !this.paused;
    this.pending = [];
    if (!this.paused) this.viewport?.scrollToOffset(0);
  }

  onTrafficScroll() {
    if (!this.paused && (this.viewport?.measureScrollOffset("top") ?? 0) > 10) {
      this.paused = true;
      this.pending = [];
    }
  }

  toggleColorMode() {
    this.colorMode = this.colorMode === "dots" ? "heat" : "dots";
  }

  /** Drag handle between the map and the traffic list. */
  startResize(ev: MouseEvent) {
    ev.preventDefault();
    const startY = ev.clientY;
    const startHeight = this.trafficHeight;

    const onMove = (e: MouseEvent) => {
      const deltaPct = ((e.clientY - startY) / window.innerHeight) * 100;
      this.trafficHeight = Math.min(75, Math.max(15, startHeight - deltaPct));
      this.cdr.markForCheck();
    };

    const onUp = () => {
      window.removeEventListener("mousemove", onMove);
      window.removeEventListener("mouseup", onUp);
    };

    window.addEventListener("mousemove", onMove);
    window.addEventListener("mouseup", onUp);
  }

  flag(code?: string): string {
    if (!code || code.length !== 2 || code === "--") return "🏴";
    const base = 0x1f1e6;
    const A = "A".charCodeAt(0);
    return String.fromCodePoint(
      base + (code.toUpperCase().charCodeAt(0) - A),
      base + (code.toUpperCase().charCodeAt(1) - A),
    );
  }

  eventClass(event: string): string {
    if (event.startsWith("DHT")) {
      if (event.includes("announce_peer")) return "ev-announce";
      if (event.includes("get_peers")) return "ev-getpeers";
      if (event.includes("find_node")) return "ev-findnode";
      return "ev-dht";
    }
    if (event.startsWith("BEP 9"))
      return event.includes("failure") ? "ev-fail" : "ev-meta";
    if (event.startsWith("Tracker")) return "ev-tracker";
    return "ev-other";
  }

  trackById(_: number, c: Connection) {
    return c.id;
  }
}
