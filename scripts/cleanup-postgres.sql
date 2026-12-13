-- Reclaim dead tuples without deleting torrent records.
\set ON_ERROR_STOP on

VACUUM (ANALYZE);
