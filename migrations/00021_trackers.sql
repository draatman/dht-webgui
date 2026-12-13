-- +goose Up
-- +goose StatementBegin

create table trackers
(
  id             serial primary key,
  url            text                     not null unique,
  scheme         text                     not null,
  status         text                     not null default 'enabled',
  -- "custom" for user-added, "imported" for those extracted from torrents
  origin         text                     not null default 'custom',
  label          text,
  last_scraped_at timestamp with time zone,
  last_error     text,
  created_at     timestamp with time zone not null,
  updated_at     timestamp with time zone not null
);
create index on trackers (status);
create index on trackers (origin);

create table tracker_scrapes
(
  tracker_id  integer                  not null references trackers on delete cascade,
  info_hash   bytea                    not null references torrents on delete cascade,
  seeders     integer,
  leechers    integer,
  completed   integer,
  peers_found integer,
  error       text,
  scraped_at  timestamp with time zone not null,
  primary key (tracker_id, info_hash)
);
create index on tracker_scrapes (info_hash);
create index on tracker_scrapes (scraped_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

drop table tracker_scrapes;
drop table trackers;

-- +goose StatementEnd
