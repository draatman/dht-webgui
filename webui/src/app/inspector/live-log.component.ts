import {
  ChangeDetectorRef,
  Component,
  OnDestroy,
  OnInit,
  inject,
} from "@angular/core";
import { CommonModule, DatePipe, DecimalPipe } from "@angular/common";
import { FormsModule } from "@angular/forms";
import { InspectorApi } from "./inspector-api.service";
import { CrawlMetrics, LogEntry } from "./models";

const MAX_LOGS = 4000;
/** Flush buffered SSE log entries at most this often (ms). */
const FLUSH_INTERVAL_MS = 250;

@Component({
  selector: "app-live-log-tab",
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe, DecimalPipe],
  templateUrl: "./live-log.component.html",
  styleUrl: "./live-log.component.scss",
})
export class LiveLogComponent implements OnInit, OnDestroy {
  private api = inject(InspectorApi);
  private cdr = inject(ChangeDetectorRef);

  logs: LogEntry[] = [];
  filtered: LogEntry[] = [];
  paused = false;
  streamConnected = true;
  followLogs = true; // auto-scroll to bottom when new entries arrive

  level = "";
  protocol = "";
  text = "";

  metrics?: CrawlMetrics;

  private metricsTimer?: ReturnType<typeof setInterval>;
  /** Buffer for batching incoming SSE log entries. */
  private logBuffer: LogEntry[] = [];
  private flushTimer?: ReturnType<typeof setInterval>;

  ngOnInit() {
    this.api.logs(800).subscribe({
      next: (res) => {
        this.logs = res.logs ?? [];
        this.applyFilters();
        // Initial load: scroll to bottom.
        setTimeout(() => this.scrollToBottom(), 0);
      },
      error: () => {
        this.logs = [];
        this.applyFilters();
      },
    });

    this.subscribeStream();
    this.loadMetrics();
    this.metricsTimer = setInterval(() => this.loadMetrics(), 3000);

    // Flush buffered log entries at a controlled rate.
    this.flushTimer = setInterval(() => this.flushBuffer(), FLUSH_INTERVAL_MS);
  }

  ngOnDestroy() {
    if (this.metricsTimer) clearInterval(this.metricsTimer);
    if (this.flushTimer) clearInterval(this.flushTimer);
  }

  private subscribeStream() {
    this.api.logStream().subscribe({
      next: (entry) => {
        if (this.paused) return;
        this.logBuffer.push(entry);
      },
      error: () => {
        this.streamConnected = false;
        setTimeout(() => {
          this.streamConnected = true;
          this.subscribeStream();
        }, 3000);
      },
    });
  }

  /** Flush buffered log entries into the logs array in one batch. */
  private flushBuffer() {
    if (this.logBuffer.length === 0) return;

    const batch = this.logBuffer.splice(0);
    // Prepend newest-first (buffer is in arrival order).
    for (let i = batch.length - 1; i >= 0; i--) {
      this.logs.unshift(batch[i]);
    }
    if (this.logs.length > MAX_LOGS) this.logs.length = MAX_LOGS;
    this.applyFilters();

    // Auto-scroll to bottom only when follow is on.
    if (this.followLogs) {
      setTimeout(() => this.scrollToBottom(), 0);
    }
  }

  /** Scroll the log stream to the bottom. */
  private scrollToBottom() {
    const el = document.querySelector(".live-log .stream");
    if (el) {
      el.scrollTop = el.scrollHeight;
    }
  }

  onLogScroll(ev: Event) {
    const el = ev.target as HTMLElement;
    const atBottom = el.scrollHeight - el.scrollTop <= el.clientHeight + 2;
    // Re-enable auto-follow when the user scrolls back to the bottom.
    this.followLogs = atBottom;
  }

  toggleFollowLogs() {
    this.followLogs = !this.followLogs;
    if (this.followLogs) {
      this.scrollToBottom();
    }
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
  }

  togglePause() {
    this.paused = !this.paused;
  }

  clear() {
    this.logs = [];
    this.filtered = [];
  }

  export() {
    const lines = this.filtered.map((l) => {
      return JSON.stringify({
        time: new Date(l.time).toISOString(),
        level: l.level,
        logger: l.logger,
        message: l.message,
        fields: l.fields,
      });
    });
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
