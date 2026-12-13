import { HttpErrorResponse } from "@angular/common/http";
import { Component, OnInit, inject } from "@angular/core";
import { CommonModule, DatePipe, DecimalPipe } from "@angular/common";
import { FormsModule } from "@angular/forms";
import { InspectorApi } from "./inspector-api.service";
import { GeoipStatus, Tracker, TrackerStats } from "./models";

@Component({
  selector: "app-trackers-geoip-tab",
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe, DecimalPipe],
  templateUrl: "./trackers-geoip.component.html",
  styleUrl: "./trackers-geoip.component.scss",
})
export class TrackersGeoipComponent implements OnInit {
  private api = inject(InspectorApi);

  trackers: Tracker[] = [];
  stats?: TrackerStats;
  geoip?: GeoipStatus;

  newTrackerUrl = "";
  newTrackerLabel = "";
  bulkText = "";

  message = "";
  uploading = false;

  ngOnInit() {
    this.refresh();
    this.loadGeoip();
  }

  refresh() {
    this.api.trackers().subscribe((res) => (this.trackers = res.trackers));
    this.api.trackerStats().subscribe((s) => (this.stats = s));
  }

  loadGeoip() {
    this.api.geoipStatus().subscribe((g) => (this.geoip = g));
  }

  addTracker() {
    if (!this.newTrackerUrl) return;
    this.api.addTracker(this.newTrackerUrl, this.newTrackerLabel).subscribe({
      next: () => {
        this.message = `Added ${this.newTrackerUrl}`;
        this.newTrackerUrl = "";
        this.newTrackerLabel = "";
        this.refresh();
      },
      error: (err: unknown) =>
        (this.message = `Error: ${httpErrorMessage(err)}`),
    });
  }

  importBulk() {
    if (!this.bulkText) return;
    this.api.importTrackers(this.bulkText).subscribe((res) => {
      this.message = `Imported ${res.added}, skipped ${res.skipped}`;
      this.bulkText = "";
      this.refresh();
    });
  }

  importFromTorrents() {
    this.api.importTrackersFromTorrents().subscribe((res) => {
      this.message = `Imported ${res.added} trackers from .torrent files`;
      this.refresh();
    });
  }

  toggle(t: Tracker) {
    const status = t.status === "enabled" ? "disabled" : "enabled";
    this.api.updateTracker(t.id, { status }).subscribe(() => this.refresh());
  }

  remove(t: Tracker) {
    if (!confirm(`Delete tracker ${t.url}?`)) return;
    this.api.deleteTracker(t.id).subscribe(() => this.refresh());
  }

  reloadGeoip() {
    this.api.geoipReload().subscribe({
      next: (res) => {
        this.geoip = res.status;
        this.message = "GeoIP reloaded";
      },
      error: (err: unknown) =>
        (this.message = `GeoIP reload error: ${httpErrorMessage(err)}`),
    });
  }

  onFileSelected(role: string, ev: Event) {
    const input = ev.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;

    this.uploading = true;
    this.api.geoipUpload(role, file).subscribe({
      next: (res) => {
        this.geoip = res.status;
        this.message = `Uploaded ${file.name} → ${res.path}`;
        this.uploading = false;
      },
      error: (err: unknown) => {
        this.message = `Upload error: ${httpErrorMessage(err)}`;
        this.uploading = false;
      },
    });
    input.value = "";
  }

  formatBytes(n?: number): string {
    if (!n) return "-";
    const units = ["B", "KB", "MB", "GB"];
    let v = n;
    let u = 0;
    while (v >= 1024 && u < units.length - 1) {
      v /= 1024;
      u++;
    }
    return `${v.toFixed(1)} ${units[u]}`;
  }

  formatEpoch(sec?: number): string {
    if (!sec) return "-";
    return new Date(sec * 1000).toISOString().slice(0, 10);
  }

  geoipFile(role: string) {
    return this.geoip?.files.find((f) => f.role === role);
  }

  trackById(_: number, t: Tracker) {
    return t.id;
  }
}

function httpErrorMessage(error: unknown): string {
  if (!(error instanceof HttpErrorResponse)) {
    return error instanceof Error ? error.message : "Unknown error";
  }

  const body: unknown = error.error;
  if (
    typeof body === "object" &&
    body !== null &&
    "error" in body &&
    typeof body.error === "string"
  ) {
    return body.error;
  }

  return error.message;
}
