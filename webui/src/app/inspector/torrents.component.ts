import { Component, OnInit, inject } from "@angular/core";
import { CommonModule, DatePipe, DecimalPipe } from "@angular/common";
import { FormsModule } from "@angular/forms";
import { InspectorApi } from "./inspector-api.service";
import {
  Channel,
  TorrentDetail,
  TorrentFile,
  TorrentRow,
} from "./models";

const CHANNELS_KEY = "bitmagnet-inspector-channels";

@Component({
  selector: "app-torrents-tab",
  standalone: true,
  imports: [CommonModule, FormsModule, DatePipe, DecimalPipe],
  templateUrl: "./torrents.component.html",
  styleUrl: "./torrents.component.scss",
})
export class TorrentsComponent implements OnInit {
  private api = inject(InspectorApi);

  rows: TorrentRow[] = [];
  total = 0;
  loading = false;

  filters = {
    q: "",
    regex: "",
    include: "",
    exclude: "",
    minSize: "",
    maxSize: "",
    minFiles: "",
    maxFiles: "",
    source: "",
    sort: "createdAt",
    order: "desc",
  };

  page = 0;
  pageSize = 50;

  channels: Channel[] = [];
  activeChannel?: string;

  selected?: TorrentRow;
  detail?: TorrentDetail;
  files: TorrentFile[] = [];
  showInspector = false;

  ngOnInit() {
    this.loadChannels();
    this.search();
  }

  search(resetPage = true) {
    if (resetPage) this.page = 0;
    this.loading = true;

    this.api
      .searchTorrents({
        q: this.filters.q || undefined,
        regex: this.filters.regex || undefined,
        include: this.filters.include || undefined,
        exclude: this.filters.exclude || undefined,
        minSize: this.filters.minSize || undefined,
        maxSize: this.filters.maxSize || undefined,
        minFiles: this.filters.minFiles || undefined,
        maxFiles: this.filters.maxFiles || undefined,
        source: this.filters.source || undefined,
        sort: this.filters.sort,
        order: this.filters.order,
        limit: this.pageSize,
        offset: this.page * this.pageSize,
      })
      .subscribe({
        next: (res) => {
          this.rows = res.torrents;
          this.total = res.total;
          this.loading = false;
          this.bumpChannelCount(res.total);
        },
        error: () => (this.loading = false),
      });
  }

  nextPage() {
    if ((this.page + 1) * this.pageSize < this.total) {
      this.page++;
      this.search(false);
    }
  }

  prevPage() {
    if (this.page > 0) {
      this.page--;
      this.search(false);
    }
  }

  reset() {
    this.filters = {
      q: "",
      regex: "",
      include: "",
      exclude: "",
      minSize: "",
      maxSize: "",
      minFiles: "",
      maxFiles: "",
      source: "",
      sort: "createdAt",
      order: "desc",
    };
    this.activeChannel = undefined;
    this.search();
  }

  openInspector(row: TorrentRow) {
    this.selected = row;
    this.showInspector = true;
    this.detail = undefined;
    this.files = [];

    this.api.torrent(row.infoHash).subscribe((d) => (this.detail = d));
    this.api
      .torrentFiles(row.infoHash)
      .subscribe((f) => (this.files = f.files));
  }

  closeInspector() {
    this.showInspector = false;
    this.selected = undefined;
  }

  scrape() {
    if (!this.selected) return;
    this.api.scrapeTorrent(this.selected.infoHash).subscribe((res) => {
      if (this.detail) this.detail.trackers = res.scrapes;
    });
  }

  // ---- Channels ----------------------------------------------------------

  private loadChannels() {
    const raw = localStorage.getItem(CHANNELS_KEY);
    if (raw) {
      try {
        this.channels = JSON.parse(raw) as Channel[];
      } catch {
        this.channels = [];
      }
    }
  }

  private saveChannels() {
    localStorage.setItem(CHANNELS_KEY, JSON.stringify(this.channels));
  }

  saveChannel() {
    const name = prompt("Channel name (saved filter):");
    if (!name) return;

    const filters: Record<string, string> = {};
    for (const [k, v] of Object.entries(this.filters)) {
      if (v) filters[k] = String(v);
    }

    const channel: Channel = {
      id: `ch-${Date.now()}`,
      name,
      filters,
      seenCount: this.total,
    };
    this.channels.push(channel);
    this.activeChannel = channel.id;
    this.saveChannels();
  }

  applyChannel(channel: Channel) {
    this.activeChannel = channel.id;
    this.filters = {
      q: channel.filters["q"] ?? "",
      regex: channel.filters["regex"] ?? "",
      include: channel.filters["include"] ?? "",
      exclude: channel.filters["exclude"] ?? "",
      minSize: channel.filters["minSize"] ?? "",
      maxSize: channel.filters["maxSize"] ?? "",
      minFiles: channel.filters["minFiles"] ?? "",
      maxFiles: channel.filters["maxFiles"] ?? "",
      source: channel.filters["source"] ?? "",
      sort: channel.filters["sort"] ?? "createdAt",
      order: channel.filters["order"] ?? "desc",
    };
    this.search();
  }

  removeChannel(channel: Channel, ev: MouseEvent) {
    ev.stopPropagation();
    this.channels = this.channels.filter((c) => c.id !== channel.id);
    if (this.activeChannel === channel.id) this.activeChannel = undefined;
    this.saveChannels();
  }

  private bumpChannelCount(total: number) {
    if (!this.activeChannel) return;
    const ch = this.channels.find((c) => c.id === this.activeChannel);
    if (ch) {
      ch.seenCount = total;
      this.saveChannels();
    }
  }

  // ---- Formatting --------------------------------------------------------

  formatBytes(n: number): string {
    if (!n) return "-";
    const units = ["B", "KB", "MB", "GB", "TB"];
    let v = n;
    let u = 0;
    while (v >= 1024 && u < units.length - 1) {
      v /= 1024;
      u++;
    }
    return `${v.toFixed(v >= 10 ? 0 : 1)} ${units[u]}`;
  }

  tree(files: TorrentFile[]): Array<{ depth: number; name: string; size: number }> {
    return files.map((f) => {
      const depth = f.path.split("/").length - 1;
      const name = f.path.split("/").slice(-1)[0];
      return { depth, name, size: f.size };
    });
  }

  trackByHash(_: number, r: TorrentRow) {
    return r.infoHash;
  }
}
