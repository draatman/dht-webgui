import {
  Component,
  EventEmitter,
  Input,
  OnChanges,
  Output,
  SimpleChanges,
} from "@angular/core";
import { DatePipe, DecimalPipe } from "@angular/common";
import { InspectorApi } from "./inspector-api.service";
import { IPInspection } from "./models";

@Component({
  selector: "app-ip-inspector",
  standalone: true,
  imports: [DatePipe, DecimalPipe],
  templateUrl: "./ip-inspector.component.html",
  styleUrl: "./ip-inspector.component.scss",
})
export class IpInspectorComponent implements OnChanges {
  @Input() ip?: string;
  @Output() closed = new EventEmitter<void>();
  @Output() openTorrent = new EventEmitter<string>();

  inspection?: IPInspection;
  loading = false;
  error?: string;

  constructor(private api: InspectorApi) {}

  ngOnChanges(changes: SimpleChanges) {
    if (changes["ip"] && this.ip) {
      this.load(this.ip);
    }
  }

  private load(ip: string) {
    this.loading = true;
    this.error = undefined;
    this.api.inspectIP(ip).subscribe({
      next: (res) => {
        this.inspection = res;
        this.loading = false;
      },
      error: () => {
        this.error = `No data recorded yet for ${ip}`;
        this.loading = false;
      },
    });
  }

  close() {
    this.closed.emit();
  }

  torrent(infoHash: string) {
    this.openTorrent.emit(infoHash);
  }

  eventEntries(): Array<[string, number]> {
    if (!this.inspection) return [];
    return Object.entries(this.inspection.stats.events).sort(
      (a, b) => b[1] - a[1],
    );
  }

  portEntries(): Array<[string, number]> {
    if (!this.inspection) return [];
    return Object.entries(this.inspection.stats.ports)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 8);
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
