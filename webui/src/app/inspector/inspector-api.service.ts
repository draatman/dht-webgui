import { HttpClient, HttpParams } from "@angular/common/http";
import { inject, Injectable, NgZone } from "@angular/core";
import { Observable } from "rxjs";
import {
  Connection,
  CrawlMetrics,
  GeoipStatus,
  IPInspection,
  IPStats,
  LogEntry,
  TorrentDetail,
  TorrentFile,
  TorrentSearchResult,
  Tracker,
  TrackerScrape,
  TrackerStats,
} from "./models";

/** Base URL for the REST/SSE API. Same origin as the web UI. */
export const apiBase = `${window.location.origin}/api`;

@Injectable({ providedIn: "root" })
export class InspectorApi {
  private http = inject(HttpClient);
  private zone = inject(NgZone);

  private url(path: string): string {
    return `${apiBase}${path}`;
  }

  /** Opens an SSE stream of live connections. */
  connectionStream(): Observable<Connection> {
    return this.sse<Connection>("/events/stream", "connection");
  }

  /** Opens an SSE stream of live log entries. */
  logStream(): Observable<LogEntry> {
    return this.sse<LogEntry>("/logs/stream", "log");
  }

  private sse<T>(path: string, eventName: string): Observable<T> {
    return new Observable<T>((subscriber) => {
      const source = new EventSource(this.url(path));

      const handler = (ev: MessageEvent) => {
        try {
          const rawData: unknown = ev.data;
          if (typeof rawData !== "string") return;
          const data = JSON.parse(rawData) as T;
          this.zone.run(() => subscriber.next(data));
        } catch {
          // Ignore malformed frames.
        }
      };

      source.addEventListener(eventName, handler as EventListener);
      source.onerror = () => {
        if (source.readyState === EventSource.CLOSED) {
          this.zone.run(() => subscriber.error(new Error("stream closed")));
        }
      };

      return () => {
        source.removeEventListener(eventName, handler as EventListener);
        source.close();
      };
    });
  }

  connections(params: {
    limit?: number;
    ip?: string;
    infoHash?: string;
    event?: string;
  }): Observable<{ connections: Connection[] }> {
    return this.http.get<{ connections: Connection[] }>(
      this.url("/connections"),
      { params: toParams(params) },
    );
  }

  logs(limit = 1000): Observable<{ logs: LogEntry[] }> {
    return this.http.get<{ logs: LogEntry[] }>(this.url("/logs"), {
      params: toParams({ limit }),
    });
  }

  stats(): Observable<CrawlMetrics> {
    return this.http.get<CrawlMetrics>(this.url("/stats"));
  }

  topIPs(limit = 20): Observable<{ ips: IPStats[] }> {
    return this.http.get<{ ips: IPStats[] }>(this.url("/ips/top"), {
      params: toParams({ limit }),
    });
  }

  inspectIP(ip: string): Observable<IPInspection> {
    return this.http.get<IPInspection>(
      this.url(`/ips/${encodeURIComponent(ip)}`),
    );
  }

  geoipStatus(): Observable<GeoipStatus> {
    return this.http.get<GeoipStatus>(this.url("/geoip/status"));
  }

  geoipReload(): Observable<{ status: GeoipStatus }> {
    return this.http.post<{ status: GeoipStatus }>(
      this.url("/geoip/reload"),
      {},
    );
  }

  geoipUpload(
    role: string,
    file: File,
  ): Observable<{ path: string; status: GeoipStatus }> {
    const form = new FormData();
    form.append("role", role);
    form.append("file", file);
    return this.http.post<{ path: string; status: GeoipStatus }>(
      this.url("/geoip/upload"),
      form,
    );
  }

  searchTorrents(
    filters: Record<string, string | number | undefined>,
  ): Observable<TorrentSearchResult> {
    return this.http.get<TorrentSearchResult>(this.url("/torrents"), {
      params: toParams(filters),
    });
  }

  torrent(infoHash: string): Observable<TorrentDetail> {
    return this.http.get<TorrentDetail>(this.url(`/torrents/${infoHash}`));
  }

  torrentFiles(
    infoHash: string,
  ): Observable<{ files: TorrentFile[]; count: number }> {
    return this.http.get<{ files: TorrentFile[]; count: number }>(
      this.url(`/torrents/${infoHash}/files`),
    );
  }

  trackers(): Observable<{ trackers: Tracker[] }> {
    return this.http.get<{ trackers: Tracker[] }>(this.url("/trackers"));
  }

  trackerStats(): Observable<TrackerStats> {
    return this.http.get<TrackerStats>(this.url("/trackers/stats"));
  }

  addTracker(url: string, label = ""): Observable<Tracker> {
    return this.http.post<Tracker>(this.url("/trackers"), { url, label });
  }

  importTrackers(
    text: string,
    origin = "custom",
  ): Observable<{ added: number; skipped: number }> {
    return this.http.post<{ added: number; skipped: number }>(
      this.url("/trackers/import"),
      { text, origin },
    );
  }

  importTrackersFromTorrents(): Observable<{ added: number }> {
    return this.http.post<{ added: number }>(
      this.url("/trackers/import-from-torrents"),
      {},
    );
  }

  updateTracker(
    id: number,
    body: { label?: string; status?: "enabled" | "disabled" },
  ): Observable<Tracker> {
    return this.http.patch<Tracker>(this.url(`/trackers/${id}`), body);
  }

  deleteTracker(id: number): Observable<{ deleted: number }> {
    return this.http.delete<{ deleted: number }>(this.url(`/trackers/${id}`));
  }

  scrapeTorrent(infoHash: string): Observable<{ scrapes: TrackerScrape[] }> {
    return this.http.post<{ scrapes: TrackerScrape[] }>(
      this.url(`/trackers/scrape/${infoHash}`),
      {},
    );
  }

  trackerPeers(
    infoHash: string,
  ): Observable<{ peers: unknown[]; count: number }> {
    return this.http.post<{ peers: unknown[]; count: number }>(
      this.url(`/trackers/peers/${infoHash}`),
      {},
    );
  }
}

function toParams(obj: object): HttpParams {
  let params = new HttpParams();
  for (const [key, value] of Object.entries(obj)) {
    if (value !== undefined && value !== null && value !== "") {
      params = params.set(key, String(value));
    }
  }
  return params;
}
