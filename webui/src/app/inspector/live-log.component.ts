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
import {
  CdkVirtualScrollViewport,
  ScrollingModule,
} from "@angular/cdk/scrolling";
import { FormsModule } from "@angular/forms";
import { Subscription, retry } from "rxjs";
import { InspectorApi, StreamStatus } from "./inspector-api.service";
import { mergeNewestById } from "./live-feed";
import { CrawlMetrics, LogEntry } from "./models";

const MAX_LOGS = 4000;

@Component({
  selector: "app-live-log-tab",
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe, DecimalPipe, ScrollingModule],
  templateUrl: "./live-log.component.html",
  styleUrl: "./live-log.component.scss",
})
export class LiveLogComponent implements OnInit, OnDestroy {
  private api = inject(InspectorApi);
  private cdr = inject(ChangeDetectorRef);
  private zone = inject(NgZone);
  @ViewChild(CdkVirtualScrollViewport) viewport?: CdkVirtualScrollViewport;

  logs: LogEntry[] = [];
  filtered: LogEntry[] = [];
  displayed: LogEntry[] = [];
  paused = false;
  batchMs = 500;
  rowLimit = 4000;
  streamStatus: StreamStatus = "connecting";
  historyError = "";

  level = "";
  protocol = "";
  text = "";

  metrics?: CrawlMetrics;

  private pending: LogEntry[] = [];
  private subscriptions = new Subscription();
  private timer?: ReturnType<typeof setInterval>;
  private metricsTimer?: ReturnType<typeof setInterval>;
  private scrollFrame?: number;
  private autoScrolling = false;

  ngOnInit() {
    const savedBatch = Number(localStorage.getItem("bitmagnet:log:batchMs"));
    if ([250, 500, 1000, 2000].includes(savedBatch)) this.batchMs = savedBatch;
    const savedLimit = Number(localStorage.getItem("bitmagnet:log:rowLimit"));
    if ([1000, 4000, 8000].includes(savedLimit)) this.rowLimit = savedLimit;
    this.subscriptions.add(
      this.api.logs(800).subscribe({
        next: (res) => {
          this.logs = mergeNewestById(this.logs, res.logs, this.rowLimit);
          this.applyFilters();
        },
        error: () => (this.historyError = "Could not load log history."),
      }),
    );

    this.subscriptions.add(
      this.api
        .logStream((status) => (this.streamStatus = status))
        .pipe(retry({ delay: 3000 }))
        .subscribe((entry) => {
          if (this.paused) return;
          this.pending.push(entry);
          if (this.pending.length > MAX_LOGS) this.pending.shift();
        }),
    );
    this.startBatchTimer();

    this.loadMetrics();
    this.metricsTimer = setInterval(() => this.loadMetrics(), 3000);
  }

  ngOnDestroy() {
    this.subscriptions.unsubscribe();
    if (this.timer) clearInterval(this.timer);
    if (this.metricsTimer) clearInterval(this.metricsTimer);
    if (this.scrollFrame !== undefined) cancelAnimationFrame(this.scrollFrame);
  }

  setBatchMs() {
    if (this.timer) clearInterval(this.timer);
    localStorage.setItem("bitmagnet:log:batchMs", String(this.batchMs));
    this.startBatchTimer();
  }

  setRowLimit() {
    localStorage.setItem("bitmagnet:log:rowLimit", String(this.rowLimit));
    this.logs = mergeNewestById(this.logs, [], this.rowLimit);
    this.applyFilters();
  }

  private startBatchTimer() {
    this.zone.runOutsideAngular(() => {
      this.timer = setInterval(() => {
        if (!this.pending.length) return;
        const batch = this.pending.splice(0);
        this.zone.run(() => {
          if (this.paused) return;
          this.logs = mergeNewestById(this.logs, batch, this.rowLimit);
          this.applyFilters();
        });
      }, this.batchMs);
    });
  }

  private loadMetrics() {
    this.api.stats().subscribe((m) => {
      this.metrics = m;
      this.cdr.markForCheck();
    });
  }

  applyFilters() {
    const needle = this.text.trim().toLowerCase();
    this.filtered = this.logs.filter((l) => {
      if (this.level && l.level.toLowerCase() !== this.level.toLowerCase())
        return false;
      if (
        this.protocol &&
        (l.protocol ?? "").toLowerCase() !== this.protocol.toLowerCase()
      )
        return false;
      if (!needle) return true;
      return (
        l.message.toLowerCase().includes(needle) ||
        (l.ip ?? "").includes(needle) ||
        (l.infoHash ?? "").toLowerCase().includes(needle) ||
        l.logger.toLowerCase().includes(needle)
      );
    });
    if (!this.paused) this.autoScrolling = true;
    this.displayed = [...this.filtered].reverse();
    if (!this.paused) this.scrollToLatest();
  }

  togglePause() {
    this.paused = !this.paused;
    this.pending = [];
    if (!this.paused) this.scrollToLatest();
  }

  onScroll() {
    if (
      !this.paused &&
      !this.autoScrolling &&
      (this.viewport?.measureScrollOffset("bottom") ?? 0) > 30
    ) {
      this.paused = true;
      this.pending = [];
    }
  }

  private scrollToLatest() {
    this.autoScrolling = true;
    if (this.scrollFrame !== undefined) cancelAnimationFrame(this.scrollFrame);
    this.scrollFrame = requestAnimationFrame(() => {
      this.viewport?.scrollToIndex(Math.max(0, this.displayed.length - 1));
      this.scrollFrame = requestAnimationFrame(() => {
        this.autoScrolling = false;
        this.scrollFrame = undefined;
      });
    });
  }

  clear() {
    this.logs = [];
    this.filtered = [];
    this.displayed = [];
    this.pending = [];
  }

  export() {
    const lines = this.filtered.map((l) =>
      JSON.stringify({
        time: new Date(l.time).toISOString(),
        level: l.level,
        logger: l.logger,
        message: l.message,
        event: l.event,
        ip: l.ip,
        infoHash: l.infoHash,
        protocol: l.protocol,
        fields: l.fields,
      }),
    );
    const blob = new Blob([lines.join("\n")], { type: "application/x-ndjson" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `bitmagnet-log-${Date.now()}.ndjson`;
    a.click();
    URL.revokeObjectURL(url);
  }

  levelClass(level: string): string {
    switch (level.toLowerCase()) {
      case "debug":
        return "lvl-debug";
      case "warn":
      case "warning":
        return "lvl-warn";
      case "error":
      case "dpanic":
      case "panic":
      case "fatal":
        return "lvl-error";
      default:
        return "lvl-info";
    }
  }

  trackById(_: number, l: LogEntry) {
    return l.id;
  }
}
