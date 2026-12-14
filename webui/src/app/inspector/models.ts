// Models mirroring the Go API payloads in internal/api and internal/events.

export interface Geo {
  found: boolean;
  countryCode?: string;
  countryName?: string;
  region?: string;
  city?: string;
  latitude?: number;
  longitude?: number;
  timezone?: string;
  asn?: number;
  asnOrg?: string;
  isp?: string;
}

export interface Connection {
  id: number;
  time: number;
  event: string;
  direction: "in" | "out";
  source: "dht" | "tracker";
  protocol: string;
  ip: string;
  port: number;
  destIP?: string;
  destPort?: number;
  infoHash?: string;
  torrentName?: string;
  nodeID?: string;
  peerID?: string;
  tracker?: string;
  bytes?: number;
  error?: string;
  geo?: Geo;
}

export interface LogEntry {
  id: number;
  time: number;
  level: string;
  logger: string;
  message: string;
  fields?: Record<string, unknown>;
  event?: string;
  ip?: string;
  infoHash?: string;
  protocol?: string;
}

export interface CrawlMetrics {
  routingTableSize: number;
  knownHashes: number;
  packetsPerSecond: number;
  infohashesPerMinute: number;
  metadataFetchPerMinute: number;
  metadataFetchSuccessRatio: number;
  totalConnections: number;
  totalInfohashes: number;
  totalMetadataFetches: number;
  trackerPeers: number;
  trackedIPs: number;
  uptimeSeconds: number;
}

export interface IPStats {
  ip: string;
  hits: number;
  hits1m: number;
  hits1h: number;
  hits24h: number;
  firstSeen: number;
  lastSeen: number;
  events: Record<string, number>;
  ports: Record<string, number>;
  infoHashes: string[];
  nodeIDs?: string[];
  peerIDs?: string[];
  reverseDNS?: string;
  lastEvent?: string;
  lastSource?: string;
  lastProtocol?: string;
  lastPort?: number;
  lastDest?: string;
}

export interface TorrentRef {
  infoHash: string;
  name?: string;
  size?: number;
  files?: number;
}

export interface IPInspection {
  stats: IPStats;
  geo?: Geo;
  torrents: TorrentRef[];
  connections: Connection[];
  nextBefore?: number;
  torrentWarning?: string;
}

export interface GeoipFileInfo {
  role: string;
  path: string;
  name: string;
  found: boolean;
  buildTime?: number;
  networks?: number;
  sizeBytes?: number;
  modTime?: number;
  error?: string;
}

export interface GeoipStatus {
  directory: string;
  updatedAt: number;
  cityReady: boolean;
  asnReady: boolean;
  countryReady: boolean;
  reloadCount: number;
  lastError?: string;
  files: GeoipFileInfo[];
  cacheSize: number;
  cacheHits: number;
  cacheMisses: number;
}

export interface TorrentRow {
  infoHash: string;
  name: string;
  size: number;
  filesCount: number;
  createdAt: number;
  seeders: number;
  leechers: number;
  source: "dht" | "tracker" | "both";
  extension?: string;
  magnet: string;
}

export interface TorrentSearchResult {
  torrents: TorrentRow[];
  total: number;
  limit: number;
  offset: number;
}

export interface TorrentFile {
  path: string;
  size: number;
  extension?: string;
}

export interface TrackerScrape {
  trackerId: number;
  url: string;
  label?: string;
  seeders: number;
  leechers: number;
  completed: number;
  peersFound: number;
  error?: string;
  scrapedAt: number;
}

export interface TorrentDetail {
  infoHash: string;
  name: string;
  size: number;
  private: boolean;
  createdAt: number;
  firstSeen?: number;
  lastSeen?: number;
  seeders?: number;
  leechers?: number;
  sources?: number;
  filesCount?: number;
  pieceLength?: number;
  magnet: string;
  trackers?: TrackerScrape[];
}

export interface Tracker {
  id: number;
  url: string;
  scheme: string;
  status: "enabled" | "disabled";
  origin: string;
  label?: string;
  lastScrapedAt?: number;
  lastError?: string;
  createdAt: number;
  updatedAt: number;
  scrapeCount: number;
  torrentCount: number;
  healthy: boolean;
}

export interface TrackerStats {
  total: number;
  enabled: number;
  disabled: number;
  healthy: number;
  withErrors: number;
  scrapesLastHour: number;
  byScheme: Record<string, number>;
  updatedAt: number;
}

export interface Channel {
  id: string;
  name: string;
  /** Query params applied when the channel is selected. */
  filters: Record<string, string>;
  /** Last seen torrent count when the channel was viewed. */
  seenCount?: number;
}
