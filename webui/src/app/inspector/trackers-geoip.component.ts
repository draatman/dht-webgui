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
  filteredTrackers: Tracker[] = [];
  trackerSearch = "";
  trackerFilter: "all" | "enabled" | "disabled" | "errors" = "all";
  stats?: TrackerStats;
  geoip?: GeoipStatus;

  newTrackerUrl = "";
  newTrackerLabel = "";
  bulkText = "";

  message = "";
  uploading = false;
  trackersLoading = false;
  trackersError = "";
  statsError = "";
  geoipError = "";

  ngOnInit() {
    this.refresh();
    this.loadGeoip();
  }

  refresh() {
    this.trackersLoading = true;
    this.trackersError = "";
    this.statsError = "";
    this.api.trackers().subscribe({
      next: (res) => {
        this.trackers = res.trackers;
        this.filterTrackers();
        this.trackersLoading = false;
      },
      error: (err: unknown) => {
        this.trackersError = `Could not load trackers: ${httpErrorMessage(err)}`;
        this.trackersLoading = false;
      },
    });
    this.api.trackerStats().subscribe({
      next: (s) => (this.stats = s),
      error: (err: unknown) => {
        this.stats = undefined;
        this.statsError = `Could not load tracker statistics: ${httpErrorMessage(err)}`;
      },
    });
  }

  filterTrackers() {
    const query = this.trackerSearch.trim().toLowerCase();
    this.filteredTrackers = this.trackers.filter((tracker) => {
      const matchesQuery =
        !query ||
        tracker.url.toLowerCase().includes(query) ||
        (tracker.label ?? "").toLowerCase().includes(query);
      const matchesStatus =
        this.trackerFilter === "all" ||
        (this.trackerFilter === "errors"
          ? !!tracker.lastError
          : tracker.status === this.trackerFilter);
      return matchesQuery && matchesStatus;
    });
  }

  loadGeoip() {
    this.geoipError = "";
    this.api.geoipStatus().subscribe({
      next: (g) => (this.geoip = g),
      error: (err: unknown) =>
        (this.geoipError = `Could not load GeoIP status: ${httpErrorMessage(err)}`),
    });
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
    this.api.importTrackers(this.bulkText).subscribe({
      next: (res) => {
        this.message = `Imported ${res.added}, skipped ${res.skipped}`;
        this.bulkText = "";
        this.refresh();
      },
      error: (err: unknown) => {
        this.message = `Import failed: ${httpErrorMessage(err)}. Some trackers may already have been imported.`;
        this.refresh();
      },
    });
  }

  importFromTorrents() {
    this.api.importTrackersFromTorrents().subscribe({
      next: (res) => {
        this.message = `Imported ${res.added} trackers from .torrent files`;
        this.refresh();
      },
      error: (err: unknown) => {
        this.message = `Import failed: ${httpErrorMessage(err)}. Some trackers may already have been imported.`;
        this.refresh();
      },
    });
  }

  toggle(t: Tracker) {
    const status = t.status === "enabled" ? "disabled" : "enabled";
    this.api.updateTracker(t.id, { status }).subscribe({
      next: () => this.refresh(),
      error: (err: unknown) =>
        (this.message = `Could not update tracker: ${httpErrorMessage(err)}`),
    });
  }

  remove(t: Tracker) {
    if (!confirm(`Delete tracker ${t.url}?`)) return;
    this.api.deleteTracker(t.id).subscribe({
      next: () => this.refresh(),
      error: (err: unknown) =>
        (this.message = `Could not delete tracker: ${httpErrorMessage(err)}`),
    });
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
    return this.geoip?.files?.find((f) => f.role === role);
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
