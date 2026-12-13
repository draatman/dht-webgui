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

  level = "";
  protocol = "";
  text = "";

  metrics?: CrawlMetrics;

  private timer?: ReturnType<typeof setInterval>;
  private metricsTimer?: ReturnType<typeof setInterval>;

  ngOnInit() {
    this.api.logs(800).subscribe((res) => {
      this.logs = res.logs;
      this.applyFilters();
    });

    this.api.logStream().subscribe((entry) => {
      if (this.paused) return;
      this.logs.unshift(entry);
      if (this.logs.length > MAX_LOGS) this.logs.length = MAX_LOGS;
      this.applyFilters();
    });

    this.loadMetrics();
    this.metricsTimer = setInterval(() => this.loadMetrics(), 3000);
  }

  ngOnDestroy() {
    if (this.timer) clearInterval(this.timer);
    if (this.metricsTimer) clearInterval(this.metricsTimer);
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
    const lines = this.filtered.map((l) =>
      JSON.stringify({
        time: new Date(l.time).toISOString(),
        level: l.level,
        logger: l.logger,
        message: l.message,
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
