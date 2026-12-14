import {
  Component,
  EventEmitter,
  Input,
  OnChanges,
  OnDestroy,
  Output,
  SimpleChanges,
} from "@angular/core";
import { DatePipe, DecimalPipe } from "@angular/common";
import { HttpErrorResponse } from "@angular/common/http";
import { Subscription } from "rxjs";
import { InspectorApi } from "./inspector-api.service";
import { IPInspection } from "./models";

@Component({
  selector: "app-ip-inspector",
  standalone: true,
  imports: [DatePipe, DecimalPipe],
  templateUrl: "./ip-inspector.component.html",
  styleUrl: "./ip-inspector.component.scss",
})
export class IpInspectorComponent implements OnChanges, OnDestroy {
  @Input() ip?: string;
  @Output() closed = new EventEmitter<void>();
  inspection?: IPInspection;
  loading = false;
  loadingMore = false;
  error?: string;
  moreError?: string;
  private request?: Subscription;

  constructor(private api: InspectorApi) {}

  ngOnChanges(changes: SimpleChanges) {
    if (changes["ip"] && this.ip) {
      this.load(this.ip);
    }
  }

  private load(ip: string) {
    this.request?.unsubscribe();
    this.loading = true;
    this.loadingMore = false;
    this.error = undefined;
    this.moreError = undefined;
    this.inspection = undefined;
    this.request = this.api.inspectIP(ip).subscribe({
      next: (res) => {
        this.inspection = res;
        this.loading = false;
      },
      error: (err: unknown) => {
        this.error =
          err instanceof HttpErrorResponse && err.status === 404
            ? `No retained data for ${ip}.`
            : `Could not load data for ${ip}.`;
        this.loading = false;
      },
    });
  }

  ngOnDestroy() {
    this.request?.unsubscribe();
  }

  loadMore() {
    const current = this.inspection;
    const ip = this.ip;
    if (!current?.nextBefore || !ip || this.loadingMore) return;
    this.loadingMore = true;
    this.moreError = undefined;
    this.request = this.api.inspectIP(ip, current.nextBefore).subscribe({
      next: (page) => {
        const torrents = new Map(current.torrents.map((t) => [t.infoHash, t]));
        for (const torrent of page.torrents) {
          if (!torrents.has(torrent.infoHash) || torrent.name) {
            torrents.set(torrent.infoHash, torrent);
          }
        }
        this.inspection = {
          ...current,
          torrents: [...torrents.values()],
          connections: [...current.connections, ...page.connections],
          nextBefore: page.nextBefore,
          torrentWarning: page.torrentWarning ?? current.torrentWarning,
        };
        this.loadingMore = false;
      },
      error: (err: unknown) => {
        this.moreError =
          err instanceof HttpErrorResponse && err.status === 410
            ? "Older history expired. Close and reopen the inspector."
            : "Could not load older activity.";
        this.loadingMore = false;
      },
    });
  }

  close() {
    this.closed.emit();
  }

  eventEntries(): Array<[string, number]> {
    if (!this.inspection) return [];
    return Object.entries(this.inspection.stats.events).sort(
      (a, b) => b[1] - a[1],
    );
  }

  portEntries(): Array<[string, number]> {
    if (!this.inspection) return [];
    return Object.entries(this.inspection.stats.ports).sort(
      (a, b) => b[1] - a[1],
    );
  }

  formatBytes(n?: number): string {
    if (!n) return "-";
    const units = ["B", "KB", "MB", "GB", "TB"];
    let v = n;
    let u = 0;
    while (v >= 1024 && u < units.length - 1) {
      v /= 1024;
      u++;
    }
    return `${v.toFixed(1)} ${units[u]}`;
  }

  flag(code?: string): string {
    if (!code || code.length !== 2 || code === "--") return "";
    const base = 0x1f1e6;
    const A = "A".charCodeAt(0);
    return String.fromCodePoint(
      base + (code.toUpperCase().charCodeAt(0) - A),
      base + (code.toUpperCase().charCodeAt(1) - A),
    );
  }
}
