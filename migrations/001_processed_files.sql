create table if not exists processed_files (
  id bigserial primary key,
  name text not null unique,
  kind text not null default '',
  content_type text not null default '',
  size_bytes bigint not null default 0,
  path text not null,
  created_at timestamptz not null default now()
);

create index if not exists idx_processed_files_created_at on processed_files (created_at desc);
